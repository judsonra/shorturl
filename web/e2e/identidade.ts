import { expect } from "@playwright/test";
import { createBdd } from "playwright-bdd";

const { When, Then } = createBdd();

When(
  "escolho inglês e o tema escuro em uma tela de 320 pixels",
  async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await page.getByRole("button", { name: "English" }).click();
    await page.getByRole("button", { name: "Toggle theme" }).click();
    await expect(page.locator("html")).toHaveCSS("color-scheme", "dark");
  },
);

Then("reconheço o 12e.link no cabeçalho e na aba", async ({ page }) => {
  const idioma = await page.locator("html").getAttribute("lang");
  await expect(page).toHaveTitle(
    idioma === "en" ? "12e.link · Shorten links" : "12e.link · Encurtar links",
  );
  const marca = page.getByRole("link", { name: "12e.link", exact: true });
  await expect(marca).toBeInViewport({ ratio: 1 });
  const icone = await page.locator('link[rel="icon"]').getAttribute("href");
  expect(icone).toMatch(/^\/[^/].*\.svg$/);
  await expect(marca.locator("img")).toHaveAttribute("src", icone!);
  await marca.locator("img").evaluate((img: HTMLImageElement) => img.decode());
});

Then("vejo a origem do nome em português", async ({ page }) => {
  await expect(page.getByRole("contentinfo")).toHaveText(
    /0x12E.*hexadecimal.*HTTP 302.*redirecionamento/,
  );
});

Then(
  "vejo a origem do nome em inglês sem rolagem horizontal",
  async ({ page }) => {
    await expect(page.getByRole("contentinfo")).toHaveText(
      /0x12E.*hexadecimal.*HTTP 302.*redirect/,
    );
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(320);
    await expect(
      page.getByRole("button", { name: "Toggle theme" }),
    ).toBeInViewport({ ratio: 1 });
  },
);

function luminancia(cor: string) {
  const [r, g, b] = cor.match(/\d+/g)!.map((valor) => {
    const canal = Number(valor) / 255;
    return canal <= 0.04045 ? canal / 12.92 : ((canal + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

Then(
  "o subtítulo do cabeçalho tem contraste de pelo menos 4,5 para 1",
  async ({ page }) => {
    const texto = await page
      .locator("header p")
      .evaluate((elemento) => getComputedStyle(elemento).color);
    const fundo = await page
      .locator("header")
      .evaluate((elemento) => getComputedStyle(elemento).backgroundImage);
    const cores = fundo.match(/rgb\([^)]+\)/g) ?? [];
    expect(cores.length).toBeGreaterThan(0);
    for (const cor of cores) {
      const contraste = (luminancia(texto) + 0.05) / (luminancia(cor) + 0.05);
      expect(contraste).toBeGreaterThanOrEqual(4.5);
    }
  },
);
