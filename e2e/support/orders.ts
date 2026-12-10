import { expect, type Page } from '@playwright/test';
import type { Doctor } from './accounts.js';

export type Patient = {
  name: string;
  surname: string;
  email: string;
  problem: string;
};

/** A patient unique to this test run, so tests never see each other's data. */
export function newPatient(label: string): Patient {
  const id = `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
  return {
    name: `E2E${label}`,
    surname: `Run${id}`,
    email: `e2e-${label.toLowerCase()}-${id}@example.com`,
    problem: `E2E ${label} ${id}: recurring symptoms for two weeks, worse in the evening.`,
  };
}

export type OrderOptions = {
  type: 'written' | 'video';
  preferredTime?: 'morning' | 'afternoon' | 'evening';
  urgent?: boolean;
  attachment?: { name: string; mimeType: string; buffer: Buffer };
};

/** Fills and submits the order form that is open on `page`. */
export async function submitOrderForm(page: Page, patient: Patient, options: OrderOptions) {
  const form = page.locator('form[enctype="multipart/form-data"]');
  await form.locator('[name="patient_name"]').fill(patient.name);
  await form.locator('[name="patient_surname"]').fill(patient.surname);
  await form.locator('[name="patient_age"]').fill('41');
  await form.locator('[name="patient_email"]').fill(patient.email);
  await form.locator('[name="patient_phone"]').fill('+38970111222');
  await form.locator('[name="medical_problem"]').fill(patient.problem);
  await form.locator('[name="allergies"]').fill('None known');
  if (options.type === 'video') {
    await form.locator('[name="preferred_time"]').selectOption(options.preferredTime ?? 'afternoon');
    if (options.urgent) await form.locator('[name="urgent"]').check();
  }
  if (options.attachment) {
    await form.locator('input[name="attachments"]').setInputFiles(options.attachment);
  }
  await form.locator('[name="terms_accepted"]').check();
  await form.getByRole('button', { name: 'Submit consultation' }).click();
  await expect(page).toHaveURL(/\/order-submitted$/);
  await expect(page.getByRole('heading', { name: 'Your consultation has been submitted' })).toBeVisible();
}

/** Orders a consultation through the doctor's public profile. */
export async function orderConsultation(page: Page, doctor: Doctor, patient: Patient, options: OrderOptions) {
  await page.goto(`/specialists/${doctor.id}`);
  const label = options.type === 'written' ? 'Written consultation' : 'Video consultation';
  await page.getByRole('button', { name: label }).click();
  await expect(page).toHaveURL(new RegExp(`/specialists/${doctor.id}/${options.type}$`));
  await submitOrderForm(page, patient, options);
}

/** Opens the logged-in doctor's consultation for `patient` from the list. */
export async function openConsultationFromList(page: Page, patient: Patient, tab = 'pending'): Promise<string> {
  await page.goto('/consultations');
  if (tab !== 'pending') {
    await page.getByRole('button', { name: new RegExp(tab, 'i') }).first().click();
  }
  const row = page.locator('#consultations-table tr', { hasText: patient.email });
  await expect(row).toBeVisible();
  await row.click();
  await expect(page).toHaveURL(/\/consultations\/[0-9a-f-]{36}$/);
  return page.url().split('/').pop()!;
}

/** A small valid PDF to attach to an order. */
export function samplePdf(name = 'e2e-results.pdf') {
  const pdf = `%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]>>endobj
trailer<</Root 1 0 R>>
%%EOF
`;
  return { name, mimeType: 'application/pdf', buffer: Buffer.from(pdf) };
}
