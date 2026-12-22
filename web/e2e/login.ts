import { createBdd } from "playwright-bdd";
import { expect } from "@playwright/test";
const { Given, When, Then } = createBdd();
Given("que abri o encurtador sem entrar", async ({ page }) => {
  await page.goto("/");
});
Then("vejo o convite para entrar no lugar do formulário", async ({ page }) => {
  await expect(
    page.getByRole("link", { name: "Entrar para continuar" }),
  ).toBeVisible();
  await expect(page.getByLabel("URL original")).toHaveCount(0);
});
When("escolho entrar", async ({ page }) => {
  await page.getByRole("link", { name: "Entrar", exact: true }).click();
});
Then("vejo o meu nome e a opção de sair", async ({ page }) => {
  await expect(page.getByText("Pessoa Teste")).toBeVisible();
  await expect(page.getByRole("button", { name: "Sair" })).toBeVisible();
});
When("escolho sair", async ({ page }) => {
  await page.getByRole("button", { name: "Sair" }).click();
});
Then("volto a ver a opção de entrar", async ({ page }) => {
  await expect(page.getByRole("link", { name: "Entrar", exact: true })).toBeVisible();
});
When("o login volta com falha", async ({ page }) => {
  await page.goto("/?login=erro");
});
Then("vejo que não foi possível entrar", async ({ page }) => {
  await expect(page.getByRole("alert")).toContainText("Não foi possível entrar");
});
When("cancelo a exclusão da conta", async ({ page }) => {
  const dialog = page.waitForEvent("dialog");
  const click = page.getByRole("button", { name: "Excluir conta" }).click();
  const aviso = await dialog;
  expect(aviso.message()).toContain("links");
  await aviso.dismiss();
  await click;
  await page.reload();
});
When("confirmo a exclusão da conta", async ({ page }) => {
  page.once("dialog", (aviso) => aviso.accept());
  await page.getByRole("button", { name: "Excluir conta" }).click();
  await expect(page.getByLabel("URL original")).toHaveCount(0);
  await page.reload();
});
