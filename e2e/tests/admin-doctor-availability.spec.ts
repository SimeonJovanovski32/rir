import { expect, test, type Page } from '@playwright/test';
import { ADMIN, DOCTORS } from '../support/accounts.js';
import { login } from '../support/auth.js';

const doctor = DOCTORS.carter;

const doctorRow = (page: Page) => page.locator('table tbody tr', { hasText: doctor.name });

// Spec 001 (US-12): the admin marks a doctor unavailable, the doctor leaves the
// public list and the profile returns 404, then the admin makes them available.
test('admin marks a doctor unavailable and available again', async ({ page }) => {
  await login(page, ADMIN.email);
  try {
    await test.step('the doctor starts available and listed publicly', async () => {
      await page.goto('/doctors');
      await expect(doctorRow(page)).toContainText('Available');
    });

    await test.step('admin marks the doctor unavailable; it holds after reload', async () => {
      await doctorRow(page).getByRole('button', { name: 'Mark unavailable' }).click();
      await expect(page).toHaveURL(/\/doctors$/);
      await page.reload();
      await expect(doctorRow(page)).toContainText('Unavailable');
      await expect(doctorRow(page).getByRole('button', { name: 'Mark available' })).toBeVisible();
    });

    await test.step('the doctor is gone from the public pages', async () => {
      const patient = await page.context().browser()!.newContext();
      const publicPage = await patient.newPage();
      try {
        await publicPage.goto('/');
        await expect(publicPage.locator('#public-doctors')).toBeVisible();
        await expect(publicPage.getByRole('link', { name: doctor.name })).toHaveCount(0);
        const profile = await publicPage.goto(`/specialists/${doctor.id}`);
        expect(profile?.status()).toBe(404);
        const order = await publicPage.goto(`/specialists/${doctor.id}/written`);
        expect(order?.status()).toBe(404);
      } finally {
        await patient.close();
      }
    });

    await test.step('admin marks the doctor available; the doctor is listed again', async () => {
      await page.goto('/doctors');
      await doctorRow(page).getByRole('button', { name: 'Mark available' }).click();
      await page.reload();
      await expect(doctorRow(page)).not.toContainText('Unavailable');
      await expect(doctorRow(page)).toContainText('Available');

      await page.goto('/');
      await expect(page.locator('#public-doctors').getByRole('link', { name: doctor.name })).toBeVisible();
      const profile = await page.goto(`/specialists/${doctor.id}`);
      expect(profile?.status()).toBe(200);
    });
  } finally {
    // Leave the seed state behind even when a step failed.
    await page.goto('/doctors');
    const restore = doctorRow(page).getByRole('button', { name: 'Mark available' });
    if (await restore.isVisible()) await restore.click();
  }
});
