import { expect, test, type Page } from '@playwright/test';
import { ADMIN, DOCTORS } from '../support/accounts.js';
import { login } from '../support/auth.js';
import { waitForMail } from '../support/mailpit.js';

const doctor = DOCTORS.carter;

const doctorRow = (page: Page) => page.locator('table tbody tr', { hasText: doctor.name });

async function openProvisionForm(page: Page) {
  await page.goto('/doctors');
  await doctorRow(page).getByRole('link', { name: 'Change provision' }).click();
  await expect(page).toHaveURL(new RegExp(`/doctors/${doctor.id}/provision$`));
}

async function submitProvision(page: Page, provision: string, reason: string) {
  const form = page.locator(`form[action="/doctors/${doctor.id}/provision"]`);
  // Skip the browser's own checks so the server's validation is what is tested.
  await form.evaluate((f: HTMLFormElement) => (f.noValidate = true));
  await form.locator('textarea[name="reason"]').fill(reason);
  await form.locator('input[name="provision"]').fill(provision);
  await form.getByRole('button', { name: 'Save and submit' }).click();
}

// Spec 002 (US-13): the admin changes a doctor's provision with a reason, invalid
// input is rejected, the doctor is emailed and sees the new value.
test('admin changes a doctor provision and the doctor is notified', async ({ page, browser }) => {
  const reason = `E2E contract update ${Date.now().toString(36)}`;
  let original: number | undefined;
  let changed = false;

  await login(page, ADMIN.email);
  try {
    await test.step('admin opens the form and reads the current provision', async () => {
      await openProvisionForm(page);
      const text = await page.getByText('Current provision:').innerText();
      original = Number(text.match(/(\d+)\s*%/)?.[1]);
      expect(Number.isInteger(original)).toBe(true);
    });
    const next = original === 35 ? 36 : 35;

    await test.step('an out-of-range provision and an empty reason are rejected', async () => {
      await submitProvision(page, '101', '');
      await expect(page.locator('input[name="provision"]')).toHaveAttribute('aria-invalid', 'true');
      await expect(page.locator('textarea[name="reason"]')).toHaveAttribute('aria-invalid', 'true');

      await page.goto('/doctors');
      await expect(doctorRow(page)).toContainText(`${original} %`);
    });

    await test.step('a valid provision is saved and shown after reload', async () => {
      await openProvisionForm(page);
      await submitProvision(page, String(next), reason);
      changed = true;
      await expect(page).toHaveURL(/\/doctors$/);
      await page.reload();
      // INTENTIONAL FAILURE (do not merge): checks the E2E failure path in CI.
      await expect(doctorRow(page)).toContainText("99 %");
    });

    await test.step('the doctor is emailed the new provision and reason', async () => {
      const mail = await waitForMail(doctor.email, [reason]);
      expect(mail.html).toContain(`${next}`);
      expect(mail.html).toContain(`${original}`);
    });

    await test.step('the doctor sees the new provision on the dashboard', async () => {
      const doctorContext = await browser.newContext();
      const doctorPage = await doctorContext.newPage();
      try {
        await login(doctorPage, doctor.email);
        await doctorPage.goto('/dashboard');
        const tile = doctorPage.locator('article', { hasText: 'Your provision' });
        await expect(tile).toContainText(`${next} %`);
        await expect(tile.locator('input, a, button')).toHaveCount(0);
      } finally {
        await doctorContext.close();
      }
    });
  } finally {
    if (changed && original !== undefined) {
      await openProvisionForm(page);
      await submitProvision(page, String(original), 'E2E test: restore the original provision');
      await expect(page).toHaveURL(/\/doctors$/);
      await expect(doctorRow(page)).toContainText(`${original} %`);
    }
  }
});
