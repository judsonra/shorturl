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

Then(
  "o fundo apresenta as treze representações corretas de 302",
  async ({ page }) => {
    const codigo = 302;
    const texto = String(codigo);
    const morse = ["-----", ".----", "..---", "...--"];
    const esperados = [
      texto,
      codigo.toString(2),
      "0o" + codigo.toString(8),
      "0x" + codigo.toString(16).toUpperCase(),
      ...[3, 5, 32, 36].map((base) => codigo.toString(base).toUpperCase()),
      Buffer.from(texto).toString("base64"),
      Buffer.from(texto).toString("hex").match(/../g)!.join(" "),
      "C".repeat(Math.floor(codigo / 100)) + "I".repeat(codigo % 100),
      [...texto].map((n) => morse[Number(n)]).join(" "),
      `HTTP/1.1 ${codigo} Found`,
    ];
    const marca = page.locator(".marca-302");
    await expect(marca).toBeVisible();
    const textos = await marca.locator("text").allTextContents();
    expect([...new Set(textos)].sort()).toEqual(esperados.sort());
  },
);

Then(
  "as representações descem em colunas verticais densas",
  async ({ page }) => {
    const { largura, colunas, vertical } = await page
      .locator(".marca-302")
      .evaluate((svg) => {
        const textos = [...svg.querySelectorAll("text")];
        return {
          largura: Number(svg.querySelector("pattern")!.getAttribute("width")),
          colunas: new Set(textos.map((t) => t.getAttribute("x"))).size,
          vertical: textos.every((t) =>
            [...t.querySelectorAll("tspan")].every(
              (s) => s.getAttribute("x") === t.getAttribute("x"),
            ),
          ),
        };
      });
    expect(vertical).toBe(true);
    expect(largura / colunas).toBeLessThanOrEqual(20);
  },
);

Then(
  "a marca é discreta e não interfere na navegação em ambos os temas",
  async ({ page, $testInfo }) => {
    const violacoes: string[] = [];
    page.on("console", (msg) => {
      if (/content.security.policy/i.test(msg.text()))
        violacoes.push(msg.text());
    });
    const resposta = await page.reload();
    expect(resposta?.headers()["content-security-policy"]).toContain(
      "default-src 'self'",
    );
    const marca = page.locator(".marca-302");
    await expect(marca).toHaveAttribute("aria-hidden", "true");
    await expect(marca).toHaveCSS("pointer-events", "none");
    await expect(marca).toHaveCSS("user-select", "none");
    expect(
      await marca.evaluate((el) => {
        (el as SVGElement).focus();
        return el.contains(document.activeElement);
      }),
    ).toBe(false);

    for (const tema of ["claro", "escuro"]) {
      if (tema === "escuro") {
        await page.getByRole("button", { name: "Alternar tema" }).click();
        await expect(page.locator("html")).toHaveCSS("color-scheme", "dark");
      }
      const fundo = await marca.evaluate((el) => {
        const estilo = getComputedStyle(el);
        const alfa = Number(estilo.opacity);
        const rgb = (cor: string) => cor.match(/\d+/g)!.map(Number);
        const tinta = rgb(estilo.color);
        const base = rgb(getComputedStyle(document.body).backgroundColor);
        return {
          alfa,
          mistura: base
            .map((v, i) => Math.round(v * (1 - alfa) + tinta[i] * alfa))
            .join(","),
        };
      });
      expect(fundo.alfa).toBeGreaterThan(0);
      expect(fundo.alfa).toBeLessThanOrEqual(0.1);
      for (const cor of await page
        .locator("footer, footer a")
        .evaluateAll((els) => els.map((el) => getComputedStyle(el).color))) {
        const a = luminancia(cor) + 0.05;
        const b = luminancia(fundo.mistura) + 0.05;
        expect(Math.max(a / b, b / a)).toBeGreaterThanOrEqual(4.5);
      }
      for (const width of [320, 390, 768, 1280, 1920]) {
        await page.setViewportSize({ width, height: 844 });
        expect(
          await page.evaluate(() => document.documentElement.scrollWidth),
        ).toBe(width);
        await expect(marca).toBeInViewport();
        if (
          $testInfo.project.name === "chromium" &&
          [390, 1280].includes(width)
        )
          await page.screenshot({
            path: `../reports/marca/${tema}-${width}.png`,
            fullPage: true,
            animations: "disabled",
          });
      }
    }
    expect(violacoes).toEqual([]);
  },
);
