// @vitest-environment jsdom
import { it, expect, vi, afterEach } from "vitest";
import {
  act,
  render,
  screen,
  fireEvent,
  cleanup,
} from "@testing-library/react";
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
it("aceita a ordem brasileira mesmo com navegador em inglês", () => {
  render(<App />);
  fireEvent.change(screen.getByLabelText("Validade"), {
    target: { value: "custom" },
  });
  const field = screen.getByLabelText<HTMLInputElement>("Data e hora");
  fireEvent.change(field, { target: { value: "05/03/2027 14:07" } });
  expect(field.value).toBe("05/03/2027 14:07");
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
    target: { value: "01/01/2099 00:00" },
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
    fireEvent.click(await screen.findByText("Copiar link"));
    expect(writeText).toHaveBeenCalledWith(link.short_url);
    expect(
      Date.parse(JSON.parse(fetcher.mock.calls[0][1].body).expires_at),
    ).toBeGreaterThan(Date.now());
    expect(await screen.findByText("Copiado!")).toBeTruthy();
  },
);
it("consulta e revoga o próprio link", async () => {
  history.replaceState({}, "", "/manage/abc12345");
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
    headers: { "Accept-Language": "pt-BR" },
  });
});
it("lista os meus links e pagina", async () => {
  history.replaceState({}, "", "/links");
  const page = (has_more: boolean) =>
    new Response(JSON.stringify({ links: [link], has_more }));
  const fetcher = vi
    .fn()
    .mockResolvedValueOnce(page(true))
    .mockResolvedValueOnce(page(false))
    .mockResolvedValueOnce(page(true));
  stubApi(fetcher);
  render(<App />);
  expect(await screen.findByText(link.short_url)).toBeTruthy();
  expect(screen.getByRole("table")).toBeTruthy();
  fireEvent.click(screen.getByText("Próximos"));
  await vi.waitFor(() => expect(fetcher).toHaveBeenCalledTimes(2));
  expect(fetcher.mock.calls[1][0]).toBe("/api/v1/urls?page=2");
  fireEvent.click(await screen.findByText("Anteriores"));
  await vi.waitFor(() => expect(fetcher).toHaveBeenCalledTimes(3));
});
it("exclui na última página e volta para a anterior se ficar vazia", async () => {
  history.replaceState({}, "", "/links");
  const page = (links: unknown[], has_more = false) =>
    new Response(JSON.stringify({ links, has_more }));
  const fetcher = vi
    .fn()
    .mockResolvedValueOnce(page([link], true))
    .mockResolvedValueOnce(page([{ ...link, status: "expired" }]))
    .mockRejectedValueOnce(new TypeError())
    .mockResolvedValueOnce(new Response(null, { status: 204 }))
    .mockResolvedValueOnce(page([]))
    .mockResolvedValueOnce(page([link]));
  stubApi(fetcher);
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = vi.fn();
  render(<App />);
  fireEvent.click(await screen.findByText("Próximos"));
  await screen.findByText("Inativo");
  fireEvent.click(screen.getByLabelText("English"));
  expect(screen.getByText("Inactive")).toBeTruthy();
  try {
    vi.useFakeTimers();
    fireEvent.click(screen.getByLabelText("Delete link " + link.code));
    const confirm = screen.getByText("Confirm deletion") as HTMLButtonElement;
    act(() => {
      vi.advanceTimersByTime(6999);
    });
    expect(confirm.disabled).toBe(true);
    act(() => {
      vi.advanceTimersByTime(1);
    });
    expect(confirm.disabled).toBe(false);
    vi.useRealTimers();
    fireEvent.click(confirm);
    expect((await screen.findByRole("alert")).textContent).toContain(
      "connection",
    );
    fireEvent.click(confirm);
    await screen.findByText("Active");
    expect(fetcher.mock.calls[3]).toEqual([
      "/api/v1/urls",
      expect.objectContaining({
        method: "DELETE",
        body: JSON.stringify({ codes: [link.code] }),
      }),
    ]);
    expect(fetcher.mock.calls[4][0]).toBe("/api/v1/urls?page=2");
    expect(fetcher.mock.calls[5][0]).toBe("/api/v1/urls?page=1");
  } finally {
    vi.useRealTimers();
    localStorage.removeItem("language");
  }
});
it("avisa que ainda não há links", async () => {
  history.replaceState({}, "", "/links");
  stubApi(
    vi.fn().mockResolvedValue(new Response('{"links":[],"has_more":false}')),
  );
  render(<App />);
  expect(await screen.findByText("Você ainda não criou links.")).toBeTruthy();
});
it("mostra a falha ao listar", async () => {
  history.replaceState({}, "", "/links");
  stubApi(vi.fn().mockRejectedValue(new TypeError()));
  render(<App />);
  expect((await screen.findByRole("alert")).textContent).toContain("conexão");
});
it("exibe recusa do servidor", async () => {
  history.replaceState({}, "", "/manage/abc12345");
  stubApi(
    vi
      .fn()
      .mockResolvedValue(new Response("Link não encontrado.", { status: 404 })),
  );
  render(<App />);
  expect((await screen.findByRole("alert")).textContent).toContain(
    "Link não encontrado",
  );
});

it("permite copiar manualmente sem popup quando o navegador bloqueia a cópia", async () => {
  stubApi(vi.fn().mockResolvedValue(new Response(JSON.stringify(link))));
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
  vi.stubGlobal(
    "fetch",
    vi.fn().mockResolvedValue(new Response("", { status: 401 })),
  );
  render(<App />);
  expect((await screen.findByText("Entrar")).getAttribute("href")).toBe(
    "/auth/login",
  );
  expect(screen.getByText("Entrar para continuar")).toBeTruthy();
  expect(screen.queryByLabelText("URL original")).toBeNull();
});
it("sai e volta a oferecer a entrada", async () => {
  const fetcher = vi
    .fn()
    .mockResolvedValueOnce(
      new Response('{"name":"","email":"pessoa@example.org"}'),
    )
    .mockResolvedValueOnce(new Response("{}"));
  vi.stubGlobal("fetch", fetcher);
  render(<App />);
  expect(await screen.findByText("pessoa@example.org")).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Sair" }));
  expect(await screen.findByText("Entrar")).toBeTruthy();
  expect(fetcher).toHaveBeenLastCalledWith("/auth/logout", { method: "POST" });
});
it("avisa quando o login volta com falha", () => {
  history.replaceState({}, "", "/?login=erro");
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError()));
  render(<App />);
  expect(screen.getByRole("alert").textContent).toContain(
    "Não foi possível entrar",
  );
});

it("avisa em inglês se a exclusão falhar e mantém a conta visível", async () => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
  vi.stubGlobal("confirm", vi.fn().mockReturnValue(true));
  vi.stubGlobal("fetch", async (_: string, init?: RequestInit) =>
    init?.method === "DELETE"
      ? new Response(null, { status: 503 })
      : Response.json({ name: "Teste" }),
  );
  localStorage.setItem("language", "en");
  try {
    render(<App />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Delete account" }),
    );
    expect(confirm).toHaveBeenCalledWith(expect.stringContaining("links"));
    const campo = screen.getByLabelText("Type DELETE to confirm");
    fireEvent.change(campo, { target: { value: "DELETE" } });
    fireEvent.click(screen.getByRole("button", { name: "Delete permanently" }));
    expect((await screen.findByRole("alert")).textContent).toContain(
      "try again",
    );
    expect(screen.getByText("Teste")).toBeTruthy();
  } finally {
    localStorage.removeItem("language");
  }
});

it.each([
  ["/privacy", "Privacy policy", "LGPD", "privacidade@trimroster.com"],
  ["/terms", "Terms of use", "18 years", "abuse@trimroster.com"],
  ["/abuse", "Report abuse", "Do not open", "abuse@trimroster.com"],
])(
  "abre %s em inglês mesmo com falha de sessão",
  (path, title, text, email) => {
    history.replaceState({}, "", path);
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError()));
    localStorage.setItem("language", "en");
    try {
      render(<App />);
      expect(document.title).toContain(title);
      expect(screen.getByRole("article").textContent).toContain(text);
      expect(
        screen.getByRole("link", { name: email }).getAttribute("href"),
      ).toBe("mailto:" + email);
      expect(document.querySelector("main form")).toBeNull();
    } finally {
      localStorage.removeItem("language");
    }
  },
);
