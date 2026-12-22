import { createBdd } from "playwright-bdd";
import { expect, type Page } from "@playwright/test";
const { When, Then } = createBdd();
When("abro a lista dos meus links", async ({ page }) => {
  await expect(
    page.getByRole("link", { name: "Gerenciar link" }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Meus links" }).first().click();
});
Then("vejo o link criado na lista", async ({ page }) => {
  await expect(page.getByText("https://example.org/doc").first()).toBeVisible();
});
When("abro os detalhes desse link", async ({ page }) => {
  await page.getByText("https://example.org/doc").first().click();
});
When("abro a lista sem entrar", async ({ page }) => {
  await page.goto("/links");
});
Then(
  "vejo a tabela de links com datas, acessos e situação",
  async ({ page }) => {
    const table = page.getByRole("table");
    for (const name of [
      "Link curto",
      "Criação",
      "Expiração",
      "Último acesso",
      "Acessos",
      "Situação",
    ])
      await expect(
        table.getByRole("columnheader", { name, exact: true }),
      ).toBeAttached();
    await expect(table.getByText("Ativo", { exact: true })).toBeVisible();
    await expect(table.getByText("Sem acessos")).toBeVisible();
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  },
);
When("volto ao formulário para criar outro", async ({ page }) => {
  await expect(
    page.getByRole("link", { name: "Gerenciar link" }),
  ).toBeVisible();
  await page.goto("/");
});
When("peço a exclusão da linha e cancelo", async ({ page }) => {
  await page.getByRole("button", { name: /^Excluir link / }).click();
  await page.getByRole("button", { name: "Cancelar" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
});
async function pauseCountdown(page: Page) {
  const now = Date.now();
  await page.clock.install({ time: now });
  await page.clock.pauseAt(now + 60000);
}
When("peço a exclusão da linha", async ({ page }) => {
  await pauseCountdown(page);
  await page.getByRole("button", { name: /^Excluir link / }).press("Enter");
});
When("seleciono dois links e peço a exclusão", async ({ page }) => {
  const boxes = page.getByRole("checkbox");
  await expect(boxes).toHaveCount(2);
  for (const box of await boxes.all()) await box.check();
  await pauseCountdown(page);
  await page.getByRole("button", { name: /Excluir selecionados.*2/ }).click();
});
Then(
  "só posso confirmar após sete segundos e a lista fica vazia",
  async ({ page }) => {
    const dialog = page.getByRole("dialog");
    const confirm = dialog.getByRole("button", { name: /Confirmar exclusão/ });
    await expect(confirm).toBeDisabled();
    await expect(dialog).toContainText("7 s");
    await page.clock.runFor(6999);
    await expect(dialog).toContainText("1 s");
    await expect(confirm).toBeDisabled();
    await page.clock.runFor(1);
    await expect(confirm).toBeEnabled();
    await confirm.click();
    await expect(page.getByText("Você ainda não criou links.")).toBeVisible();
  },
);
