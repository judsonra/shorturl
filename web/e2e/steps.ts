import { createBdd } from "playwright-bdd";
import { expect } from "@playwright/test";
const { Given, When, Then } = createBdd();
// O provedor de teste aprova o login sem tela e volta para a página inicial.
Given("que abri o encurtador", async ({ page }) => {
  await page.goto("/auth/login");
  await expect(page.getByRole("button", { name: "Sair" })).toBeVisible();
});
When("crio um link de um dia", async ({ page }) => {
  await page.getByLabel("URL original").fill("https://example.org/doc");
  await page.getByLabel("Validade").selectOption("1");
  await page.getByRole("button", { name: "Encurtar link" }).click();
});
Then("posso copiar os dois endereços", async ({ page }) => {
  await page.evaluate(() =>
    Object.defineProperty(navigator, "clipboard", {
      value: {
        writeText: async (value: string) => {
          document.body.dataset.copy = value;
        },
      },
    }),
  );
  for (const [name, pattern] of [
    ["Copiar link", /\/[A-Za-z0-9]{8}$/],
    ["Copiar gestão", /\/manage\/.+#.+/],
  ] as const) {
    await page.getByRole("button", { name, exact: true }).click();
    await expect(page.locator("body")).toHaveAttribute("data-copy", pattern);
  }
});
When("abro a gestão privada", async ({ page }) => {
  await page.getByRole("link", { name: "Gerenciar link" }).click();
});
Then("vejo o contador zerado", async ({ page }) => {
  await expect(page.getByText("0", { exact: true })).toBeVisible();
});
When("confirmo a invalidação", async ({ page }) => {
  await page.getByText("Invalidar link").click();
  await page.getByText("Confirmar invalidação").click();
});
Then("o estado muda para invalidado", async ({ page }) => {
  await expect(page.getByText("Invalidado")).toBeVisible();
});
When(
  "alterno o tema e tento encurtar um endereço inválido",
  async ({ page }) => {
    await page.getByLabel("Alternar tema").click();
    await expect(page.locator("html")).toHaveClass(/dark/);
    await page.getByLabel("URL original").fill("ftp://example.com");
    await page.getByLabel("URL original").press("Enter");
  },
);
Then(
  "vejo a orientação de correção sem rolagem horizontal",
  async ({ page }) => {
    await expect(page.getByRole("alert")).toContainText("https://");
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  },
);
When("abro a gestão sem a chave", async ({ page }) => {
  await page.goto("/manage/abcdefgh");
});
Then("vejo um aviso sobre o link privado", async ({ page }) => {
  await expect(page.getByRole("alert")).toContainText("privado");
});

Then(
  "o ícone fica separado do exemplo e do endereço digitado",
  async ({ page }) => {
    const field = page.getByLabel("URL original");
    await field.focus();
    for (const value of ["", "https://example.org"]) {
      await field.fill(value);
      const gap = await field.evaluate((input) => {
        const icon = input.parentElement!.querySelector("svg")!;
        const style = getComputedStyle(input);
        const start =
          input.getBoundingClientRect().left +
          parseFloat(style.borderLeftWidth) +
          parseFloat(style.paddingLeft);
        return start - icon.getBoundingClientRect().right;
      });
      expect(gap).toBeGreaterThanOrEqual(8);
    }
  },
);

Then(
  "os prazos aparecem em ordem crescente com dois anos selecionados",
  async ({ page }) => {
    const select = page.getByLabel("Validade");
    await expect(select.locator("option")).toHaveText([
      "1 dia",
      "1 semana",
      "1 mês",
      "6 meses",
      "1 ano",
      "2 anos",
      "Personalizado",
    ]);
    await expect(select.locator("option:checked")).toHaveText("2 anos");
    await select.selectOption({ label: "Personalizado" });
    await expect(page.getByLabel("Data e hora")).toBeVisible();
  },
);

When("escolho inglês e recarrego a página", async ({ page }) => {
  await page.getByRole("button", { name: "English" }).click({ timeout: 2500 });
  await page.reload();
});
Then("posso criar e gerenciar o link em inglês", async ({ page }) => {
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(
    page.getByLabel("Validity").locator("option:checked"),
  ).toHaveText("2 years");
  await page.getByLabel("Original URL").fill("https://example.org");
  await page.getByRole("button", { name: "Shorten link" }).click();
  await page.getByRole("link", { name: "Manage link" }).click();
  await expect(page.getByText("Active", { exact: true })).toBeVisible();
});
Then("posso voltar ao português sem sair da gestão", async ({ page }) => {
  await page.getByRole("button", { name: "Português" }).click();
  await expect(page.getByText("Ativo", { exact: true })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("lang", "pt-BR");
});

When("abro uma gestão com chave inválida em inglês", async ({ page }) => {
  await page.goto("/auth/login");
  await page.getByRole("button", { name: "English" }).click();
  const response = page.waitForResponse((res) =>
    res.url().includes("/api/v1/urls/abc12345"),
  );
  await page.goto("/manage/abc12345#bad");
  const result = await response;
  expect(result.status()).toBe(403);
  expect(result.headers()["content-language"]).toBe("en");
});
Then(
  "a recusa aparece em inglês e pode ser lida em português",
  async ({ page }) => {
    await expect(page.getByRole("alert")).toHaveText("Invalid management key.");
    await page.getByRole("button", { name: "Português" }).click();
    await expect(page.getByRole("alert")).toHaveText(
      "Chave de gestão inválida.",
    );
  },
);

Given("que abri o encurtador sem a API moderna de cópia", async ({ page }) => {
  await page.addInitScript(() => {
    if (navigator.clipboard)
      Object.defineProperty(navigator, "clipboard", { value: undefined });
  });
  await page.route("**/api/v1/urls", (route) =>
    route.fulfill({
      status: 201,
      json: {
        short_url: "http://example.org/abc12345",
        management_url: "http://example.org/manage/abc12345#test",
        expires_at: "2030-01-01T00:00:00Z",
      },
    }),
  );
  await page.goto("/auth/login");
});
Then(
  "copio o link e a gestão sem abrir uma janela",
  async ({ page, browserName }) => {
    const dialogs: string[] = [];
    page.on("dialog", async (dialog) => {
      dialogs.push(dialog.type());
      await dialog.dismiss();
    });
    for (const [name, value] of [
      ["Copiar link", "http://example.org/abc12345"],
      ["Copiar gestão", "http://example.org/manage/abc12345#test"],
    ]) {
      const button = page.getByRole("button", { name, exact: true });
      await button.click();
      expect(dialogs).toEqual([]);
      await expect(button).toHaveText("Copiado!");
      if (browserName === "firefox") {
        await page.evaluate(() => {
          const input = document.createElement("textarea");
          document.body.append(input);
          input.focus();
        });
        await page.keyboard.press("ControlOrMeta+v");
        await expect(page.locator("textarea").last()).toHaveValue(value);
      }
    }
  },
);

Then("a página declara um ícone que carrega como imagem", async ({ page }) => {
  const icon = page.locator('link[rel="icon"]');
  await expect(icon).toHaveCount(1);
  const href = await icon.evaluate((link: HTMLLinkElement) => link.href);
  const response = await page.request.get(href);
  expect(response.status()).toBe(200);
  expect(response.headers()["content-type"]).toContain("image/svg+xml");
  // Loading in the page also proves that the CSP accepts the icon.
  const width = await page.evaluate(async (src) => {
    const image = new Image();
    image.src = src;
    await image.decode();
    return image.width;
  }, href);
  expect(width).toBeGreaterThan(0);
});
