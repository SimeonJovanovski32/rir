import { expect, type Page } from '@playwright/test';
import { PASSWORD } from './accounts.js';
import { freshCode, waitForNextStep } from './totp.js';

/** Signs in with password and TOTP and waits until the user is past /auth. */
export async function login(page: Page, email: string): Promise<void> {
  for (let attempt = 1; ; attempt++) {
    await page.goto('/auth/login');
    await page.locator('input[name="email"]').fill(email);
    await page.locator('input[name="password"]').fill(PASSWORD);
    await page.getByRole('button', { name: 'Login' }).click();
    await expect(page).toHaveURL(/\/auth\/2fa$/);

    await page.locator('input[name="totp_code"]').fill(await freshCode(email));
    await page.getByRole('button', { name: 'Verify' }).click();
    await page.waitForLoadState('domcontentloaded');
    if (!page.url().includes('/auth/')) return;

    // The server refuses a code whose window was already used by this account,
    // e.g. by a previous run or a retry seconds ago. Start over in the next
    // window; the error page has no code field to try again on.
    const replayed = await page.getByText('already used').isVisible();
    if (!replayed || attempt >= 2) break;
    await waitForNextStep();
  }
  await expect(page, `login as ${email}`).not.toHaveURL(/\/auth\//);
}
