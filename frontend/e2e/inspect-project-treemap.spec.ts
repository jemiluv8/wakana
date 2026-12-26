import { createHash, randomBytes } from "node:crypto";

import { expect, test } from "playwright/test";

type MailHogMessage = {
  Content: { Body: string };
  Created: string;
  To: Array<{ Mailbox: string; Domain: string }>;
};

test("inspect the Wakana project treemap", async ({ page, request }) => {
  const email = "mohammedjemilu@yahoo.com";
  const apiBase = "http://[::1]:5509/api/v1";
  const mailHogUrl = "http://[::1]:8025/api/v2/messages?limit=50";
  const codeVerifier = randomBytes(32).toString("base64url");
  const codeChallenge = createHash("sha256")
    .update(codeVerifier)
    .digest("base64url");
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  page.on("console", (message) => {
    if (message.type() === "error") errors.push(message.text());
  });

  const requestedAt = Date.now();
  const createResponse = await request.post(`${apiBase}/auth/otp/create`, {
    data: {
      email,
      code_challenge: codeChallenge,
      challenge_method: "S256",
      set_cookie: false,
    },
  });
  expect(createResponse.status()).toBe(202);
  console.log("OTP create:", await createResponse.json());

  let code: string | undefined;
  for (let attempt = 0; attempt < 30 && !code; attempt += 1) {
    const messagesResponse = await request.get(mailHogUrl);
    expect(messagesResponse.ok()).toBeTruthy();
    const messages = (await messagesResponse.json()) as {
      items: MailHogMessage[];
    };
    const message = messages.items.find(
      (item) =>
        Date.parse(item.Created) >= requestedAt - 1000 &&
        item.To.some(
          (recipient) => `${recipient.Mailbox}@${recipient.Domain}` === email
        )
    );
    code = message?.Content.Body.match(/\b\d{6}\b/)?.[0];
    if (!code) await page.waitForTimeout(500);
  }
  expect(code, "No fresh OTP found in MailHog for the shared account").toMatch(
    /^\d{6}$/
  );

  const verifyResponse = await request.post(`${apiBase}/auth/otp/verify`, {
    data: { email, otp: code, code_verifier: codeVerifier },
  });
  expect(verifyResponse.status()).toBe(201);
  const authResult = await verifyResponse.json();
  const storedSession = {
    token: authResult.data.token,
    user: authResult.data.user,
    lastValidatedAt: Date.now(),
  };
  expect(storedSession.token).toBeTruthy();

  await page.goto("/auth/login");
  await page.evaluate((session) => {
    localStorage.setItem("wakana.auth", JSON.stringify(session));
  }, storedSession);
  await page.goto("/projects/wakana");
  await page.waitForLoadState("networkidle");
  await page.screenshot({
    path: "../screenshots/wakana-project-treemap.png",
    fullPage: true,
  });

  const treemap = await page
    .getByRole("img", { name: "File activity treemap" })
    .count();
  const emptyState = await page
    .getByText("No file activity in this date range.")
    .count();
  const rectangles = await page
    .locator("svg[aria-label='File activity treemap'] rect")
    .count();
  console.log(JSON.stringify({ treemap, emptyState, rectangles, errors }));
  expect(treemap + emptyState).toBeGreaterThan(0);
});
