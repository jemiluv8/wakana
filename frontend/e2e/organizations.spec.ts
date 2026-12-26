import { expect, type Page, test } from "playwright/test";

test("invitation survives sign-in and joins the organization", async ({
  browser,
  page,
  request,
}) => {
  test.setTimeout(90000);
  page.setDefaultTimeout(12000);
  const id = Date.now();
  const owner = "owner" + id + "@example.test";
  const member = "member" + id + "@example.test";
  const name = "Acme " + id;
  const slug = "acme" + id;
  const mail = async (email: string, pattern: RegExp) => {
    let match: string | undefined;
    await expect
      .poll(
        async () => {
          if (process.env.E2E_CAPTURE_URL) {
            const response = await request.get(process.env.E2E_CAPTURE_URL);
            match = String(await response.json()).match(pattern)?.[1];
          } else {
            const response = await request.get(
              (process.env.MAILHOG_URL ?? "http://127.0.0.1:8025") +
                "/api/v2/messages?limit=50"
            );
            const { items } = (await response.json()) as {
              items: Array<{
                Content: { Body: string };
                To: Array<{ Mailbox: string; Domain: string }>;
              }>;
            };
            match = items
              .filter((m) =>
                m.To.some((r) => r.Mailbox + "@" + r.Domain === email)
              )
              .map((m) => m.Content.Body.match(pattern)?.[1])
              .find(Boolean);
          }
          return Boolean(match);
        },
        { timeout: 12000 }
      )
      .toBeTruthy();
    return match!;
  };
  const login = async (p: Page, email: string) => {
    await expect(p.locator('input[name="code_challenge"]')).toHaveValue(/\S+/);
    await p.getByPlaceholder("Email address").fill(email);
    await p.getByRole("button", { name: "Continue" }).click();
    await p
      .locator('input[inputmode="numeric"]')
      .fill(await mail(email, /<span>\s*(\d{6})\s*<\/span>/));
  };
  await page.goto("/auth/login");
  await login(page, member);
  await expect(page).toHaveURL(/\/dashboard/);
  const recipient = await browser.newPage();
  await page.goto("/auth/login");
  await login(page, owner);
  await expect(page).toHaveURL(/\/dashboard/);
  const invite = async (name: string, slug: string) => {
    await page.goto("/settings/organizations");
    await page.getByRole("button", { name: "New organization" }).click();
    await page.getByLabel("Name", { exact: true }).fill(name);
    await page.getByRole("textbox", { name: /^Slug/ }).fill(slug);
    await page.getByRole("button", { name: "Create", exact: true }).click();
    await page.getByRole("link", { name: new RegExp(name) }).click();
    await page.getByLabel("Invite a member").fill(member);
    await page.getByRole("button", { name: "Send invitation" }).click();
    await expect(page.getByText("pending", { exact: true })).toBeVisible();
    return mail(
      member,
      new RegExp(
        'href="(https?://[^"]+/invitations/' + slug + '[?]token=[a-f0-9]+)"'
      )
    );
  };
  const link = await invite(name, slug);
  recipient.setDefaultTimeout(12000);
  await recipient.goto(link);
  await expect(recipient).toHaveURL(/\/auth\/login$/);
  await login(recipient, member);
  await expect(
    recipient.getByText("Join " + name, { exact: true })
  ).toBeVisible();
  await recipient.getByRole("button", { name: "Accept invitation" }).click();
  await expect(recipient).toHaveURL(/\/dashboard/);
  await expect(recipient.getByText("You joined " + name)).toBeVisible();
  await recipient.goto("/settings/organizations");
  await expect(
    recipient.getByLabel("Dashboard workspace").locator("option")
  ).toHaveText(["Personal", name]);
  await page.reload();
  await expect(page.getByRole("row").filter({ hasText: member })).toContainText(
    "accepted"
  );
  await recipient
    .getByLabel("Dashboard workspace")
    .selectOption({ label: name });
  await expect(recipient).toHaveURL(/settings\/organizations$/);
  await recipient.setViewportSize({ width: 390, height: 844 });
  expect(
    await recipient.evaluate(() => document.documentElement.scrollWidth)
  ).toBeLessThanOrEqual(390);
  const second = await invite("Second " + id, "second" + id);
  await recipient.goto(second);
  await recipient.getByRole("button", { name: "Decline" }).click();
  await expect(recipient).toHaveURL(/\/dashboard/);
  await page.reload();
  await expect(page.getByRole("row").filter({ hasText: member })).toContainText(
    "declined"
  );
  await recipient.close();
});
