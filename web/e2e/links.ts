import { createBdd } from "playwright-bdd";
import { expect } from "@playwright/test";
const { When, Then } = createBdd();
When("abro a lista dos meus links", async ({ page }) => {
  await page.getByRole("link", { name: "Meus links" }).first().click();
});
Then("vejo o link criado na lista", async ({ page }) => {
  await expect(
    page.getByText("https://example.org/doc").first(),
  ).toBeVisible();
});
When("abro os detalhes desse link", async ({ page }) => {
  await page.locator("li a").first().click();
});
When("abro a lista sem entrar", async ({ page }) => {
  await page.goto("/links");
});
