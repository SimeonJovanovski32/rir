import { expect, test } from '@playwright/test';
import { DOCTORS } from '../support/accounts.js';
import { login } from '../support/auth.js';
import { waitForMail } from '../support/mailpit.js';
import { newPatient, openConsultationFromList, orderConsultation } from '../support/orders.js';
import { currentStep, freshCode, totpAt, totpSecretFor } from '../support/totp.js';

// US-04, US-09, US-15 (F3, F6, F11): the doctor answers a written consultation,
// confirms it with a TOTP code, and the patient gets the signed opinion.
test('doctor answers a written consultation and the patient gets the signed opinion', async ({ page, browser }) => {
  const doctor = DOCTORS.mitchell;
  const patient = newPatient('Answer');
  const answer = `E2E opinion ${patient.surname}: check TSH and free T4 and repeat in six weeks.`;

  await test.step('patient orders a written consultation', async () => {
    await orderConsultation(page, doctor, patient, { type: 'written' });
  });

  const doctorContext = await browser.newContext();
  const doctorPage = await doctorContext.newPage();
  try {
    await test.step('doctor opens the consultation and writes the answer', async () => {
      await login(doctorPage, doctor.email);
      await openConsultationFromList(doctorPage, patient);
      await doctorPage.getByRole('button', { name: 'Write answer' }).click();
      await expect(doctorPage).toHaveURL(/\/answer$/);
      await doctorPage.locator('.ql-editor').fill(answer);
    });

    const dialog = doctorPage.locator('#answer-consultation-dialog');

    await test.step('a wrong TOTP code does not submit and keeps the text', async () => {
      const secret = totpSecretFor(doctor.email);
      const valid = [-1, 0, 1].map((d) => totpAt(secret, currentStep() + d));
      const wrong = ['000000', '111111', '222222'].find((c) => !valid.includes(c))!;

      await doctorPage.getByRole('button', { name: 'Submit', exact: true }).click();
      await expect(dialog).toBeVisible();
      await dialog.locator('input[name="totp_code"]').fill(wrong);
      await dialog.getByRole('button', { name: 'Submit answer' }).click();
      await expect(dialog.locator('input[name="totp_code"]')).toHaveAttribute('aria-invalid', 'true');
      await expect(doctorPage).toHaveURL(/\/answer$/);
      await expect(doctorPage.locator('.ql-editor')).toContainText(answer);
    });

    await test.step('the right TOTP code submits the answer', async () => {
      if (!(await dialog.isVisible())) {
        await doctorPage.getByRole('button', { name: 'Submit', exact: true }).click();
      }
      await dialog.locator('input[name="totp_code"]').fill(await freshCode(doctor.email));
      await dialog.getByRole('button', { name: 'Submit answer' }).click();
      await expect(doctorPage).toHaveURL(/\/consultations\/[0-9a-f-]{36}$/);
    });

    await test.step('after reload the consultation is finished, read-only and signed', async () => {
      await expect
        .poll(
          async () => {
            await doctorPage.reload();
            return doctorPage.locator('#signature-status').innerText();
          },
          { timeout: 30_000, intervals: [1000, 2000] },
        )
        .toContain('The signature is valid');
      await expect(doctorPage.getByLabel('Consultation status')).toHaveValue(/finished/i);
      await expect(doctorPage.getByText(answer)).toBeVisible();
      await expect(doctorPage.getByRole('button', { name: 'Write answer' })).toHaveCount(0);
    });
  } finally {
    await doctorContext.close();
  }

  await test.step('patient receives the opinion by email', async () => {
    const mail = await waitForMail(patient.email, [answer]);
    expect(mail.html).toContain('Sarah Mitchell');
    expect(mail.html).toContain('Ed25519');
  });
});
