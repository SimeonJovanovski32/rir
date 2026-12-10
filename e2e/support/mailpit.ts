import { expect, request } from '@playwright/test';

const MAILPIT_URL = process.env.MAILPIT_URL ?? 'http://localhost:8025';

export type Mail = { id: string; subject: string; html: string; text: string };

/**
 * Waits until Mailpit holds a message to `to` whose text contains every string
 * in `contains`, and returns it. Messages are sent by River workers, so this
 * polls.
 */
export async function waitForMail(
  to: string,
  contains: string[] = [],
  timeout = 30_000,
): Promise<Mail> {
  const api = await request.newContext({ baseURL: MAILPIT_URL });
  let found: Mail | undefined;
  try {
    await expect
      .poll(
        async () => {
          const search = await api.get('/api/v1/search', {
            params: { query: `to:"${to}"`, limit: 50 },
          });
          if (!search.ok()) return false;
          const { messages } = (await search.json()) as {
            messages: { ID: string; Subject: string }[];
          };
          for (const message of messages ?? []) {
            const res = await api.get(`/api/v1/message/${message.ID}`);
            const body = (await res.json()) as { HTML: string; Text: string };
            const all = `${message.Subject}\n${body.Text}\n${body.HTML}`;
            if (contains.every((s) => all.includes(s))) {
              found = { id: message.ID, subject: message.Subject, html: body.HTML, text: body.Text };
              return true;
            }
          }
          return false;
        },
        { timeout, intervals: [500, 1000, 2000], message: `email to ${to} containing ${contains.join(', ')}` },
      )
      .toBe(true);
  } finally {
    await api.dispose();
  }
  return found!;
}
