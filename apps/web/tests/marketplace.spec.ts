import { expect, test } from "@playwright/test";
test("marketplace exposes upcoming bakes and workspace navigation", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: /Good bread/ })).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Upcoming bakery drops" }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Baker workspace" }).click();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
});
