import { expect, test } from '@playwright/test';
import { DOCTORS } from '../support/accounts.js';
import { login } from '../support/auth.js';
import { waitForMail } from '../support/mailpit.js';
import { newPatient, openConsultationFromList, submitOrderForm } from '../support/orders.js';

const ZONE = 'Europe/Skopje';

/** Date parts of `date` in Europe/Skopje, the zone the app shows times in. */
function skopjeParts(date: Date) {
  const parts = Object.fromEntries(
    new Intl.DateTimeFormat('en-GB', {
      timeZone: ZONE,
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      hourCycle: 'h23',
    })
      .formatToParts(date)
      .map((p) => [p.type, p.value]),
  );
  return parts as Record<'year' | 'month' | 'day' | 'hour' | 'minute', string>;
}

const datetimeLocal = (d: Date) => {
  const p = skopjeParts(d);
  return `${p.year}-${p.month}-${p.day}T${p.hour}:${p.minute}`;
};
const appointmentText = (d: Date) => {
  const p = skopjeParts(d);
  return `${p.day}.${p.month}.${p.year} ${p.hour}:${p.minute}`;
};

// US-03, US-05, US-06, US-07 (F2, F4, F5): the patient orders an urgent video
// consultation, the doctor schedules it, the patient gets the time and a
// personal link, and the link explains that the call has not started yet.
test('patient orders a video consultation, doctor schedules it, patient gets the link', async ({ page, browser }) => {
  const doctor = DOCTORS.bennett;
  const patient = newPatient('Video');
  // Within the 24 h allowed for urgent consultations, outside the join window.
  const appointment = new Date(Date.now() + 3 * 60 * 60 * 1000);
  appointment.setSeconds(0, 0);

  await test.step('patient orders an urgent afternoon video consultation at the video price', async () => {
    await page.goto(`/specialists/${doctor.id}`);
    await page.getByRole('button', { name: 'Video consultation' }).click();
    await expect(page.locator('article header')).toContainText('Price: 140');
    await submitOrderForm(page, patient, { type: 'video', preferredTime: 'afternoon', urgent: true });
    await waitForMail(patient.email, [doctor.name]);
  });

  const doctorContext = await browser.newContext();
  const doctorPage = await doctorContext.newPage();
  try {
    await test.step('doctor sees the preferred time and cannot schedule in the past', async () => {
      await login(doctorPage, doctor.email);
      await openConsultationFromList(doctorPage, patient);
      await expect(doctorPage.getByLabel('Urgent')).toHaveValue('true');
      await doctorPage.getByRole('button', { name: 'Schedule' }).click();
      await expect(doctorPage).toHaveURL(/\/schedule$/);
      await expect(doctorPage.getByLabel('Preferred time by patient')).toHaveValue(/afternoon/i);

      await doctorPage.locator('#scheduled_at_local').fill(datetimeLocal(new Date(Date.now() - 60 * 60 * 1000)));
      await doctorPage.getByRole('button', { name: 'Schedule' }).click();
      await expect(doctorPage.getByText('Scheduled time needs to be in the future')).toBeVisible();
    });

    await test.step('doctor schedules the call; after reload it is scheduled', async () => {
      await doctorPage.locator('#scheduled_at_local').fill(datetimeLocal(appointment));
      await doctorPage.getByRole('button', { name: 'Schedule' }).click();
      await expect(doctorPage).toHaveURL(/\/consultations\/[0-9a-f-]{36}$/);
      await doctorPage.reload();
      await expect(doctorPage.getByLabel('Consultation status')).toHaveValue(/scheduled/i);
      await expect(doctorPage.getByRole('button', { name: 'Schedule' })).toHaveCount(0);
    });
  } finally {
    await doctorContext.close();
  }

  await test.step('patient gets the time and a personal link that is not open yet', async () => {
    const when = appointmentText(appointment);
    const mail = await waitForMail(patient.email, [when]);
    expect(mail.html).toContain('has scheduled your video consultation');
    const link = mail.html.match(/href="([^"]*\/video\/[^"]+)"/)?.[1];
    expect(link, 'join link in the email').toBeTruthy();

    // The link carries the public host; open its path on the app under test.
    const url = new URL(link!.replaceAll('&amp;', '&'));
    await page.goto(url.pathname + url.search);
    await expect(page.getByRole('heading', { name: "Your video consultation hasn't started yet" })).toBeVisible();
    await expect(page.getByText(when)).toBeVisible();
  });
});
