import { createBdd } from "playwright-bdd";
import { expect, test, type Page } from "@playwright/test";

const { Before, Given, When, Then } = createBdd();
let scenario = 0;
Before(async ({ context }) => {
  await context.setExtraHTTPHeaders({
    "X-Forwarded-For": `10.20.${test.info().workerIndex}.${++scenario}`,
  });
});
const destination = "https://example.org/doc";
const submit = (page: Page) =>
  page.getByRole("button", { name: "Encurtar link", exact: true }).click();
const manage = (page: Page) =>
  page.getByRole("link", { name: "Gerenciar link" });
const short = (page: Page) => page.getByRole("link", { name: /^http/ });

async function customDate(page: Page, days: number) {
  const value = await page.evaluate((offset) => {
    const d = new Date();
    d.setDate(d.getDate() + offset);
    d.setHours(12, 0, 0, 0);
    return new Date(d.getTime() - d.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, 16);
  }, days);
  const [date, time] = value.split("T");
  await page
    .getByLabel("Data e hora")
    .fill(date.split("-").reverse().join("/") + " " + time);
  return value;
}

const dates = new WeakMap<Page, { expected: string; actual: string }>();
When("encurto com validade {string}", async ({ page }, term: string) => {
  await page.getByLabel("URL original").fill(destination);
  await page.getByLabel("Validade").selectOption({ label: term });
  await page.clock.setFixedTime(new Date());
  const custom = term === "Personalizado" ? await customDate(page, 12) : "";
  const response = page.waitForResponse("**/api/v1/urls");
  await submit(page);
  const result = await response;
  expect(result.status()).toBe(201);
  const link = await result.json();
  const expected = await page.evaluate(
    ({ term, custom, created }) => {
      if (custom) return new Date(custom).toISOString();
      const d = term === "2 anos" ? new Date(created) : new Date();
      if (term === "1 dia" || term === "1 semana")
        d.setDate(d.getDate() + (term === "1 dia" ? 1 : 7));
      else if (term === "2 anos") {
        const month = d.getUTCMonth();
        d.setUTCFullYear(d.getUTCFullYear() + 2);
        if (d.getUTCMonth() !== month) d.setUTCDate(0);
      } else {
        const months = term === "1 mês" ? 1 : term === "6 meses" ? 6 : 12;
        const last = new Date(
          d.getFullYear(),
          d.getMonth() + months + 1,
          0,
        ).getDate();
        d.setMonth(d.getMonth() + months, Math.min(last, d.getDate()));
      }
      return d.toISOString();
    },
    { term, custom, created: link.created_at },
  );
  dates.set(page, { expected, actual: link.expires_at });
});
Then(
  "o resultado mostra o vencimento correspondente a {string}",
  async ({ page }, term: string) => {
    const { expected, actual } = dates.get(page)!;
    expect(new Date(actual).toISOString(), term).toBe(expected);
    const label = await page.evaluate(
      (iso) =>
        new Date(iso).toLocaleString("pt-BR", {
          dateStyle: "short",
          timeStyle: "short",
        }),
      expected,
    );
    await expect(
      page.getByText("Válido até " + label, { exact: true }),
    ).toBeVisible();
  },
);
When(
  /^tento encurtar com data personalizada (vazia|no passado|acima de dois anos)$/,
  async ({ page }, kind: string) => {
    await page.getByLabel("URL original").fill(destination);
    await page.getByLabel("Validade").selectOption("custom");
    if (kind !== "vazia")
      await customDate(page, kind === "no passado" ? -1 : 800);
    await submit(page);
  },
);
When("envio o formulário vazio", async ({ page }) => {
  await submit(page);
});
When("tento encurtar um endereço de loopback", async ({ page }) => {
  await page.getByLabel("URL original").fill("http://127.0.0.1");
  const response = page.waitForResponse("**/api/v1/urls");
  await submit(page);
  expect((await response).status()).toBe(400);
});
Given("que a conexão falhará na criação", async ({ page }) => {
  await page.route("**/api/v1/urls", (r) => r.abort("connectionfailed"));
});
Given("que a criação atingiu a cota", async ({ page }) => {
  await page.route("**/api/v1/urls", (r) =>
    r.fulfill({
      status: 429,
      body: "Limite atingido. Tente no próximo minuto.",
    }),
  );
});
Then("o formulário informa {string}", async ({ page }, message: string) => {
  await expect(page.getByRole("alert")).toHaveText(message);
  const language = await page.locator("html").getAttribute("lang");
  await expect(
    page.getByRole("button", {
      name: language === "en" ? "Shorten link" : "Encurtar link",
      exact: true,
    }),
  ).toBeEnabled();
});
When("escolho o tema escuro e recarrego", async ({ page }) => {
  await page.getByLabel("Alternar tema").click();
  await expect(page.locator("html")).toHaveClass(/dark/);
  await page.reload();
});
Then("o tema permanece escuro", async ({ page }) => {
  await expect(page.locator("html")).toHaveClass(/dark/);
});
async function visit(page: Page) {
  const url = await page.locator("main strong").innerText();
  expect(new URL(url).origin).toBe(new URL(page.url()).origin);
  const response = await page.request.get(url, { maxRedirects: 0 });
  expect(response.status()).toBe(302);
  expect(response.headers().location).toBe(destination);
}
When("acesso o link uma vez e atualizo a gestão", async ({ page }) => {
  await expect(page.getByText("Sem acessos")).toBeVisible();
  await visit(page);
  await page.getByRole("button", { name: "Atualizar" }).click();
});
Then("vejo um acesso com data e hora", async ({ page }) => {
  await expect(page.locator("dd").first()).toHaveText("1");
  await expect(page.locator("dd").nth(1)).toHaveText(/\d+\/\d+\/\d+.*\d+:\d+/);
});
When("cancelo a invalidação", async ({ page }) => {
  await page.getByRole("button", { name: "Invalidar link" }).click();
  await page.getByRole("button", { name: "Cancelar" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
});
Then("o link continua ativo e redireciona", async ({ page }) => {
  await page.reload();
  await expect(page.getByText("Ativo", { exact: true })).toBeVisible();
  await visit(page);
});
When("abro a gestão após o vencimento", async ({ page }) => {
  await page.route("**/api/v1/urls/*", async (route) => {
    const response = await route.fetch({ maxRedirects: 0 });
    expect(response.status()).toBe(200);
    await route.fulfill({
      response,
      json: {
        ...(await response.json()),
        status: "expired",
        created_at: new Date(Date.now() - 172800000).toISOString(),
        expires_at: new Date(Date.now() - 86400000).toISOString(),
      },
    });
  });
  await manage(page).click();
});
async function inactive(page: Page, status: string) {
  await expect(page.getByText(status, { exact: true })).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Invalidar link" }),
  ).toHaveCount(0);
}
Then("vejo {string} sem opção de invalidar", async ({ page }, status: string) =>
  inactive(page, status),
);
Then(
  "ao recarregar vejo {string} sem opção de invalidar",
  async ({ page }, status: string) => {
    await page.reload();
    await inactive(page, status);
  },
);
When("o navegador bloqueia a cópia do link", async ({ page }) => {
  await page.evaluate(() => {
    Object.defineProperty(navigator, "clipboard", {
      value: {
        writeText: async () => {
          throw new DOMException("Blocked", "NotAllowedError");
        },
      },
    });
    document.execCommand = () => false;
  });
  await page.getByRole("button", { name: "Copiar link", exact: true }).click();
});
Then(
  "o endereço curto aparece selecionado para cópia manual",
  async ({ page }) => {
    const field = page.getByLabel("Copie o endereço abaixo");
    const url = await short(page).innerText();
    await expect(field).toHaveValue(url);
    await expect(field).toHaveJSProperty("readOnly", true);
    await expect
      .poll(() =>
        field.evaluate((el: HTMLInputElement) => [
          el.selectionStart,
          el.selectionEnd,
        ]),
      )
      .toEqual([0, url.length]);
  },
);
const previous = new WeakMap<Page, string>();
When("escolho encurtar outro link", async ({ page }) => {
  previous.set(page, await short(page).innerText());
  await page.getByRole("link", { name: "Encurtar outro link" }).click();
});
Then(
  "posso criar um novo endereço a partir do formulário vazio",
  async ({ page }) => {
    const input = page.getByLabel("URL original");
    await expect(input).toHaveValue("");
    await expect(page.getByLabel("Validade")).toHaveValue("default");
    await input.fill("https://example.org/novo");
    await submit(page);
    await expect(short(page)).toBeVisible();
    expect(await short(page).innerText()).not.toBe(previous.get(page));
    await manage(page).click();
    await expect(
      page.getByText("https://example.org/novo", { exact: true }),
    ).toBeVisible();
  },
);
When("encurto {string} e abro a gestão", async ({ page }, url: string) => {
  await page.getByLabel("URL original").fill(url);
  await submit(page);
  await manage(page).click();
});
Then(
  "a gestão mostra {string} como URL original",
  async ({ page }, url: string) => {
    await expect(page.getByText(url, { exact: true })).toBeVisible();
  },
);
