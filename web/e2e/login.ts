import { createBdd } from "playwright-bdd";
import { expect } from "@playwright/test";
const { When, Then } = createBdd();
When("escolho entrar", async ({ page }) => {
  await page.getByRole("link", { name: "Entrar" }).click();
});
Then("vejo o meu nome e a opção de sair", async ({ page }) => {
  await expect(page.getByText("Pessoa Teste")).toBeVisible();
  await expect(page.getByRole("button", { name: "Sair" })).toBeVisible();
});
When("escolho sair", async ({ page }) => {
  await page.getByRole("button", { name: "Sair" }).click();
});
Then("volto a ver a opção de entrar", async ({ page }) => {
  await expect(page.getByRole("link", { name: "Entrar" })).toBeVisible();
});
When("o login volta com falha", async ({ page }) => {
  await page.goto("/?login=erro");
});
Then("vejo que não foi possível entrar", async ({ page }) => {
  await expect(page.getByRole("alert")).toContainText("Não foi possível entrar");
});
