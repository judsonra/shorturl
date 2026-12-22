import { expect } from "@playwright/test";
import { createBdd } from "playwright-bdd";

const { When, Then } = createBdd();

When("abro o seletor de validade após o erro", async ({ page }) => {
  await expect(page.getByRole("alert")).toBeVisible();
  await page.getByRole("button", { name: "Abrir seletor" }).click();
  await expect(
    page.getByRole("combobox", { name: "Ano", exact: true }),
  ).toBeVisible();
});

Then("posso acessar a gestão pelo resultado", async ({ page }) => {
  await expect(
    page.getByRole("link", { name: "Gerenciar link" }),
  ).toBeVisible();
});

When("cancelo o diálogo e consulto a gestão", async ({ page }) => {
  await page.getByRole("button", { name: "Cancelar" }).click();
  await page.locator("tbody a").first().click();
});

When("peço para invalidar o link", async ({ page }) => {
  await page.getByText("Invalidar link").click();
});

Then(
  "uso {string} sem rolagem horizontal de 320 a 1920 pixels",
  async ({ page, $testInfo }, tela: string) => {
    await expect(page.locator("main .panel").first()).toBeVisible();
    if (["privacidade", "termos", "denuncia"].includes(tela))
      await expect(page.getByRole("article")).toBeVisible();
    if (tela.startsWith("excluir") || tela === "invalidar")
      await expect(page.getByRole("dialog")).toBeVisible();

    for (const width of [320, 390, 768, 1280, 1920]) {
      await page.setViewportSize({ width, height: width < 768 ? 680 : 1000 });
      const contexto = tela + "-" + width;
      const problemas = await page.evaluate(() => {
        const erros: string[] = [];
        if (document.documentElement.scrollWidth > innerWidth)
          erros.push("rolagem horizontal");
        for (const el of document.querySelectorAll(
          "header, main, footer, dialog[open], .panel, a, button, select, input",
        )) {
          const box = el.getBoundingClientRect();
          if (!box.width) continue;
          const nome = el.getAttribute("aria-label") || el.tagName;
          if (
            box.left < -0.5 ||
            box.right > innerWidth + 0.5 ||
            (el.matches("dialog, .panel") && el.scrollWidth > el.clientWidth)
          )
            erros.push(nome + " fora da tela");
          if (
            el.matches("input, select") &&
            parseFloat(getComputedStyle(el).fontSize) < 16
          )
            erros.push(nome + " fonte pequena");
          const alvo =
            el
              .closest("label:has(input[type=checkbox])")
              ?.getBoundingClientRect() ?? box;
          if (
            el.matches("a, button, input, select") &&
            Math.min(alvo.width, alvo.height) < 44
          )
            erros.push(nome + " alvo pequeno");
        }
        return erros;
      });
      expect.soft(problemas, contexto).toEqual([]);
      if (tela === "links") {
        const tabela = page.getByRole("table");
        const rotulo = tabela.locator(".mobile-label").first();
        if (width < 1024) await expect(rotulo).toBeVisible();
        else {
          await expect(rotulo).toBeHidden();
          expect
            .soft((await tabela.boundingBox())!.width, contexto)
            .toBeGreaterThan(width * 0.8);
        }
      }
      if (process.env.CAPTURAS && $testInfo.project.name === "chromium")
        await page.screenshot({
          path: process.env.CAPTURAS + "/" + contexto + ".png",
          fullPage: true,
        });
    }
  },
);
