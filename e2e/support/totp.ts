import { createHmac } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

// The development seed gives every account the same TOTP secret. It is read
// from the seed file, so the tests never carry a secret of their own. These
// accounts exist only in local and CI databases built from that seed.
const seedPath = fileURLToPath(
  new URL('../../resources/config/cybermedico/compose.sql', import.meta.url),
);

const STEP_SECONDS = 30;

export function totpSecretFor(email: string): string {
  const seed = readFileSync(seedPath, 'utf8');
  const escaped = email.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  // users (id, email, password_hash, name, totp_secret, ...)
  const row = new RegExp(`'${escaped}',\\s*'[^']*',\\s*'[^']*',\\s*'([A-Z2-7]+)'`);
  const match = seed.match(row);
  if (!match) {
    throw new Error(`No TOTP secret for ${email} in the development seed`);
  }
  return match[1];
}

function base32Decode(input: string): Buffer {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
  let bits = 0;
  let value = 0;
  const out: number[] = [];
  for (const char of input.replace(/=+$/, '').toUpperCase()) {
    const index = alphabet.indexOf(char);
    if (index < 0) throw new Error('Invalid base32 character in TOTP secret');
    value = (value << 5) | index;
    bits += 5;
    if (bits >= 8) {
      out.push((value >>> (bits - 8)) & 0xff);
      bits -= 8;
    }
  }
  return Buffer.from(out);
}

/** RFC 6238 code (SHA-1, 6 digits, 30 s) for the given time step. */
export function totpAt(secret: string, step: number): string {
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(step));
  const hmac = createHmac('sha1', base32Decode(secret)).update(counter).digest();
  const offset = hmac[hmac.length - 1] & 0x0f;
  const binary = hmac.readUInt32BE(offset) & 0x7fffffff;
  return String(binary % 1_000_000).padStart(6, '0');
}

export function currentStep(now = Date.now()): number {
  return Math.floor(now / 1000 / STEP_SECONDS);
}

// The server refuses a code whose step is not newer than the last one the user
// used. Remember the step each account used in this run and wait for the next
// window when needed.
const lastUsedStep = new Map<string, number>();

export async function waitForNextStep(): Promise<void> {
  const msLeft = STEP_SECONDS * 1000 - (Date.now() % (STEP_SECONDS * 1000));
  await new Promise((resolve) => setTimeout(resolve, msLeft + 500));
}

/** A code for `email` that this run has not used yet. */
export async function freshCode(email: string): Promise<string> {
  const last = lastUsedStep.get(email);
  if (last !== undefined && currentStep() <= last) {
    await waitForNextStep();
  }
  const step = currentStep();
  lastUsedStep.set(email, step);
  return totpAt(totpSecretFor(email), step);
}
