import { expect, test } from '@playwright/test';
import { DOCTORS } from '../support/accounts.js';
import { login } from '../support/auth.js';
import { waitForMail } from '../support/mailpit.js';
import { newPatient, openConsultationFromList, samplePdf, submitOrderForm } from '../support/orders.js';

// US-01, US-02 (F1): a patient finds a specialist, orders a written consultation
// with an attachment, gets a confirmation email, and the doctor sees the order.
test('patient orders a written consultation and the doctor sees it', async ({ page, browser }) => {
  const doctor = DOCTORS.wilson;
  const patient = newPatient('Written');
  const attachment = samplePdf();

  await test.step('patient filters the public list and opens the specialist', async () => {
    await page.goto('/');
    await page.locator('select[name="specialization"]').selectOption(doctor.specialization);
    const cards = page.locator('#public-doctors article');
    await expect(cards).toHaveCount(1);
    await expect(cards.first()).toContainText(doctor.specialization);
    await cards.getByRole('link', { name: doctor.name }).click();
    await expect(page).toHaveURL(new RegExp(`/specialists/${doctor.id}$`));
  });

  await test.step('patient submits the written order with a PDF', async () => {
    await page.getByRole('button', { name: 'Written consultation' }).click();
    await expect(page.getByText(doctor.name).first()).toBeVisible();
    await submitOrderForm(page, patient, { type: 'written', attachment });
  });

  await test.step('patient receives the confirmation email', async () => {
    const mail = await waitForMail(patient.email, [patient.name, doctor.name]);
    expect(mail.html).toContain('was received');
  });

  await test.step('doctor sees the consultation with its data and attachment', async () => {
    const doctorContext = await browser.newContext();
    const doctorPage = await doctorContext.newPage();
    try {
      await login(doctorPage, doctor.email);
      await openConsultationFromList(doctorPage, patient);

      for (const phase of ['loaded', 'after reload']) {
        if (phase === 'after reload') await doctorPage.reload();
        await expect(doctorPage.getByLabel('Patient name')).toHaveValue(patient.name);
        await expect(doctorPage.getByLabel('Consultation status')).toHaveValue(/pending/i);
        await expect(doctorPage.getByLabel('Medical problem')).toHaveValue(patient.problem);
        await expect(doctorPage.getByRole('link', { name: attachment.name })).toBeVisible();
      }
    } finally {
      await doctorContext.close();
    }
  });
});
