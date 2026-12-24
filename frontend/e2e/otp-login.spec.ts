import { expect, test } from "playwright/test";

type MailHogMessage = {
  Content: { Body: string };
  To: Array<{ Mailbox: string; Domain: string }>;
};

const mailHogUrl = process.env.MAILHOG_URL ?? "http://127.0.0.1:8025";

test("signs in with the code received by email", async ({ page, request }) => {
  const email = `otp-${Date.now()}@example.test`;
  await page.goto("/auth/login");
  await expect(page.locator('input[name="code_challenge"]')).toHaveValue(/\S+/);
  await page.getByPlaceholder("Email address").fill(email);
  await page.getByRole("button", { name: "Continue" }).click();

  await expect(page.getByText(email)).toBeVisible();
  await expect
    .poll(async () => {
      const response = await request.get(
        `${mailHogUrl}/api/v2/messages?limit=50`
      );
      expect(response.ok()).toBeTruthy();
      const messages = (await response.json()) as { items: MailHogMessage[] };
      const message = messages.items.find((item) =>
        item.To.some(
          (recipient) => `${recipient.Mailbox}@${recipient.Domain}` === email
        )
      );
      return message?.Content.Body.match(/\b\d{6}\b/)?.[0];
    })
    .toMatch(/^\d{6}$/);

  const response = await request.get(`${mailHogUrl}/api/v2/messages?limit=50`);
  const messages = (await response.json()) as { items: MailHogMessage[] };
  const message = messages.items.find((item) =>
    item.To.some(
      (recipient) => `${recipient.Mailbox}@${recipient.Domain}` === email
    )
  );
  const code = message?.Content.Body.match(/\b\d{6}\b/)?.[0];
  expect(code).toMatch(/^\d{6}$/);

  await page.locator("input[inputmode='numeric']").fill(code!);
  await page.getByRole("button", { name: "Verify Email Address" }).click();
  await expect(page).toHaveURL(/\/dashboard/);
});
