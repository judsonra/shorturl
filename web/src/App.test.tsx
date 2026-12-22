// @vitest-environment jsdom
import { it, expect, vi, afterEach } from "vitest";
import { render, screen, fireEvent, cleanup } from "@testing-library/react";
import App from "./App";
// A consulta da conta responde como um serviço sem login configurado, para não
// consumir a resposta simulada de cada teste.
function stubApi(fetcher: (...args: any[]) => unknown) {
  vi.stubGlobal("fetch", (path: string, init?: RequestInit) =>
    path === "/api/v1/me"
      ? Promise.resolve(new Response("", { status: 404 }))
      : fetcher(path, init),
  );
}
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  history.replaceState({}, "", "/");
});
it("recusa validade acima de dois anos", async () => {
  render(<App />);
  fireEvent.change(screen.getByLabelText("URL original"), {
    target: { value: "https://example.org" },
  });
  fireEvent.change(screen.getByLabelText("Validade"), {
    target: { value: "custom" },
  });
  fireEvent.change(screen.getByLabelText("Data e hora"), {
    target: { value: "2099-01-01T00:00" },
  });
  fireEvent.click(screen.getByText("Encurtar link"));
  expect((await screen.findByRole("alert")).textContent).toContain("2 anos");
});
it("avisa se a criação falhar", async () => {
  stubApi(vi.fn().mockRejectedValue(new TypeError()));
  render(<App />);
  fireEvent.change(screen.getByLabelText("URL original"), {
    target: { value: "https://example.org" },
  });
  fireEvent.click(screen.getByText("Encurtar link"));
  expect((await screen.findByRole("alert")).textContent).toContain("conexão");
});

const link = {
  code: "abc12345",
  url: "https://example.org",
  short_url: "https://short.test/abc12345",
  management_url: "https://short.test/manage/abc12345#token",
  created_at: new Date().toISOString(),
  expires_at: new Date().toISOString(),
  last_accessed_at: new Date().toISOString(),
  status: "active",
  click_count: 7,
};
it.each(["1", "7", "1m", "6m", "1y"])(
  "cria com prazo %s e copia",
  async (duration) => {
    const fetcher = vi
      .fn()
      .mockResolvedValue(new Response(JSON.stringify(link)));
    stubApi(fetcher);
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: { writeText },
    });
    render(<App />);
    fireEvent.change(screen.getByLabelText("URL original"), {
      target: { value: link.url },
    });
    fireEvent.change(screen.getByLabelText("Validade"), {
      target: { value: duration },
    });
    fireEvent.click(screen.getByText("Encurtar link"));
    fireEvent.click(await screen.findByText("Copiar gestão"));
    expect(writeText).toHaveBeenCalledWith(link.management_url);
    expect(
      Date.parse(JSON.parse(fetcher.mock.calls[0][1].body).expires_at),
    ).toBeGreaterThan(Date.now());
    expect(await screen.findByText("Copiado!")).toBeTruthy();
  },
);
it("consulta e revoga com autorização privada", async () => {
  history.replaceState({}, "", "/manage/abc12345#token");
  const fetcher = vi
    .fn()
    .mockResolvedValueOnce(new Response(JSON.stringify(link)))
    .mockResolvedValueOnce(new Response(null, { status: 204 }));
  stubApi(fetcher);
  HTMLDialogElement.prototype.showModal = vi.fn();
  HTMLDialogElement.prototype.close = vi.fn();
  render(<App />);
  expect(await screen.findByText("7")).toBeTruthy();
  fireEvent.click(screen.getByText("Invalidar link"));
  fireEvent.click(screen.getByText("Confirmar invalidação"));
  expect(await screen.findByText("Invalidado")).toBeTruthy();
  expect(fetcher).toHaveBeenLastCalledWith("/api/v1/urls/abc12345", {
    method: "DELETE",
    headers: { Authorization: "Bearer token", "Accept-Language": "pt-BR" },
  });
});
it("exige chave para gerenciar", async () => {
  history.replaceState({}, "", "/manage/abc12345");
  render(<App />);
  expect((await screen.findByRole("alert")).textContent).toContain("chave");
});
it("exibe recusa do servidor", async () => {
  history.replaceState({}, "", "/manage/abc12345#erro");
  stubApi(vi.fn().mockResolvedValue(new Response("Chave inválida", { status: 403 })),
  );
  render(<App />);
  expect((await screen.findByRole("alert")).textContent).toContain(
    "Chave inválida",
  );
});

it("permite copiar manualmente sem popup quando o navegador bloqueia a cópia", async () => {
  stubApi(vi.fn().mockResolvedValue(new Response(JSON.stringify(link))),
  );
  Object.defineProperty(navigator, "clipboard", {
    configurable: true,
    value: { writeText: vi.fn().mockRejectedValue(new Error("denied")) },
  });
  render(<App />);
  fireEvent.change(screen.getByLabelText("URL original"), {
    target: { value: link.url },
  });
  fireEvent.click(screen.getByText("Encurtar link"));
  fireEvent.click(await screen.findByText("Copiar link"));
  const field = await screen.findByLabelText<HTMLInputElement>(
    "Copie o endereço abaixo",
  );
  expect(field.value).toBe(link.short_url);
  expect(field.selectionEnd).toBe(link.short_url.length);
  expect(screen.queryByText("Copiado!")).toBeNull();
});

it("mostra entrar sem sessão", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response("", { status: 401 })));
  render(<App />);
  expect((await screen.findByText("Entrar")).getAttribute("href")).toBe("/auth/login");
  expect(screen.getByText("Entrar para encurtar")).toBeTruthy();
  expect(screen.queryByLabelText("URL original")).toBeNull();
});
it("sai e volta a oferecer a entrada", async () => {
  const fetcher = vi
    .fn()
    .mockResolvedValueOnce(new Response('{"name":"","email":"pessoa@example.org"}'))
    .mockResolvedValueOnce(new Response("{}"));
  vi.stubGlobal("fetch", fetcher);
  render(<App />);
  expect(await screen.findByText("pessoa@example.org")).toBeTruthy();
  fireEvent.click(screen.getByText("Sair"));
  expect(await screen.findByText("Entrar")).toBeTruthy();
  expect(fetcher).toHaveBeenLastCalledWith("/auth/logout", { method: "POST" });
});
it("avisa quando o login volta com falha", () => {
  history.replaceState({}, "", "/?login=erro");
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError()));
  render(<App />);
  expect(screen.getByRole("alert").textContent).toContain("Não foi possível entrar");
});
