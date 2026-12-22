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
  const en = (await page.locator("html").getAttribute("lang")) === "en";
  await expect(
    page.getByRole("button", { name: en ? "Sign out" : "Sair" }),
  ).toBeVisible();
});
When("escolho sair", async ({ page }) => {
  await page.getByRole("button", { name: "Sair" }).click();
});
Then("volto a ver a opção de entrar", async ({ page }) => {
  await expect(
    page.getByRole("link", { name: "Entrar", exact: true }),
  ).toBeVisible();
});
When("o login volta com falha", async ({ page }) => {
  await page.goto("/?login=erro");
});
Then("vejo que não foi possível entrar", async ({ page }) => {
  await expect(page.getByRole("alert")).toContainText(
    "Não foi possível entrar",
  );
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
  await page.getByLabel("Digite EXCLUIR para confirmar").fill("EXCLUIR");
  await page.getByRole("button", { name: "Excluir definitivamente" }).click();
  await expect(page.getByLabel("URL original")).toHaveCount(0);
  await page.reload();
});

When(
  "aceito o primeiro aviso de exclusão em {string}",
  async ({ page }, idioma) => {
    const en = idioma === "en";
    await expect(page.getByText("Pessoa Teste")).toBeVisible();
    if (en && (await page.locator("html").getAttribute("lang")) !== "en") {
      await page.setViewportSize({ width: 320, height: 640 });
      await page.getByRole("button", { name: "English" }).click();
      await page.getByRole("button", { name: "Toggle theme" }).click();
    }
    const aviso = page.waitForEvent("dialog");
    const click = page
      .getByRole("button", { name: en ? "Delete account" : "Excluir conta" })
      .click();
    const dialog = await aviso;
    expect(dialog.message()).toContain(
      en ? "cannot be undone" : "irreversível",
    );
    await dialog.accept();
    await click;
    await expect(
      page.getByText(dialog.message(), { exact: true }),
    ).toBeVisible();
  },
);

const definitivo = /^(Excluir definitivamente|Delete permanently)$/;
const instrucao = /^(Digite EXCLUIR para confirmar|Type DELETE to confirm)$/;

Then(
  "vejo o mesmo aviso e só posso excluir com {string} exatamente",
  async ({ page }, palavra) => {
    const campo = page.getByLabel(instrucao);
    const botao = page.getByRole("button", { name: definitivo });
    await expect(campo).toBeFocused();
    await expect(botao).toBeInViewport({ ratio: 1 });
    await expect(botao).toBeDisabled();
    for (const valor of [
      palavra.toLowerCase(),
      palavra.slice(1),
      " " + palavra,
      palavra === "DELETE" ? "EXCLUIR" : "DELETE",
    ]) {
      await campo.fill(valor);
      await expect(botao).toBeDisabled();
    }
    await campo.fill(palavra);
    await expect(botao).toBeEnabled();
    await campo.press("End");
    await campo.press("Space");
    await expect(botao).toBeDisabled();
    await campo.press("Backspace");
    await expect(botao).toBeEnabled();
  },
);

When("cancelo a segunda confirmação", async ({ page }) => {
  await page.getByRole("button", { name: /^(Cancelar|Cancel)$/ }).click();
  await expect(page.getByLabel(instrucao)).toBeHidden();
  await page.reload();
});

Then(
  "o campo de confirmação está vazio e a exclusão bloqueada",
  async ({ page }) => {
    await expect(page.getByLabel(instrucao)).toHaveValue("");
    await expect(page.getByRole("button", { name: definitivo })).toBeDisabled();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toBeHidden();
    await expect(
      page.getByRole("button", { name: /^(Excluir conta|Delete account)$/ }),
    ).toBeFocused();
  },
);
