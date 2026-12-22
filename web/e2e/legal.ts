import { expect } from "@playwright/test";
import { createBdd } from "playwright-bdd";

const { When, Then } = createBdd();

Then(
  "apenas o rodapé oferece as três páginas públicas",
  async ({ page }) => {
    await expect(page.getByRole("alert")).toBeVisible();
    for (const rota of ["/privacy", "/terms", "/abuse"]) {
      await expect(page.locator(`a[href="${rota}"]`)).toHaveCount(1);
      await expect(page.locator(`footer a[href="${rota}"]`)).toBeVisible();
    }
  },
);

When("acesso a página pública {string} sem entrar", async ({ page }, rota) => {
  expect((await page.goto(rota))?.status()).toBe(200);
});

Then("leio {string} e encontro {string}", async ({ page }, titulo, texto) => {
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(titulo);
  await expect(page.getByRole("article")).toContainText(texto);
});

Then(
  "a página cabe na tela e oferece o contato {string}",
  async ({ page }, canal) => {
    const contato = canal + "@trimroster.com";
    await expect(page.getByRole("link", { name: contato })).toHaveAttribute(
      "href",
      "mailto:" + contato,
    );
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(320);
  },
);
