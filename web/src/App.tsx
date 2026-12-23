import { ConfirmarExclusao } from "./ConfirmarExclusao";
import { CustomExpiry } from "./CustomExpiry";
import { dateError, limitFor, parseInput, type Draft } from "./dates";
import { LinksTable } from "./LinksTable";
import { LegalArticle, LegalLinks, pages } from "./Legal";
import simbolo from "./favicon.svg?no-inline";
import { LanguageContext, useLocale, type Language } from "./i18n";
import { useEffect, useState, useRef } from "react";
import type { FormEvent } from "react";
import {
  Link2,
  ArrowRight,
  Copy,
  Check,
  Sun,
  Moon,
  CalendarClock,
  ShieldCheck,
  ChartNoAxesColumn,
  ArrowUpRight,
  RefreshCw,
  LogOut,
} from "lucide-react";

export type LinkData = {
  code: string;
  url: string;
  short_url: string;
  created_at: string;
  expires_at: string;
  last_accessed_at: string | null;
  click_count: number;
  status: "active" | "expired" | "revoked";
};
const api = "/api/v1/urls";
const message = (err: unknown) =>
  err instanceof TypeError
    ? "Confira sua conexão e tente novamente."
    : String(err);
async function request(language: Language, path: string, init: RequestInit) {
  const res = await fetch(api + path, {
    ...init,
    headers: { "Accept-Language": language, ...init.headers },
  });
  if (!res.ok)
    throw (
      (await res.text()).trim() || "Não foi possível concluir. Tente novamente."
    );
  return res;
}
// HTTP on a LAN can lack the Clipboard API. Keep the fallback in the click handler.
function copySelection(value: string) {
  const previous = document.activeElement;
  const field = document.createElement("textarea");
  field.value = value;
  field.readOnly = true;
  field.style.cssText =
    "position:fixed;top:0;left:0;opacity:0;pointer-events:none";
  document.body.append(field);
  try {
    field.focus({ preventScroll: true });
    field.select();
    return document.execCommand("copy");
  } catch {
    return false;
  } finally {
    field.remove();
    if (previous instanceof HTMLElement)
      previous.focus({ preventScroll: true });
  }
}

function CopyButton({ value, name }: { value: string; name: string }) {
  const { t } = useLocale();
  const [state, setState] = useState<"idle" | "copied" | "manual">("idle");
  const timer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(timer.current), []);
  async function copy() {
    let copied = false;
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(value);
        copied = true;
      }
    } catch {
      // The browser can deny clipboard access even over HTTPS.
    }
    window.clearTimeout(timer.current);
    if (!copied && !copySelection(value)) {
      setState("manual");
      return;
    }
    setState("copied");
    timer.current = window.setTimeout(() => setState("idle"), 2000);
  }
  return (
    <>
      <button
        type="button"
        className="soft"
        onClick={copy}
        aria-label={name}
        aria-live="polite"
      >
        {state === "copied" ? <Check size={17} /> : <Copy size={17} />}
        {state === "copied" ? t("Copiado!") : name}
      </button>
      {state === "manual" && (
        <label className="w-full">
          <span>{t("Copie o endereço abaixo")}</span>
          <input
            readOnly
            autoFocus
            value={value}
            onFocus={(event) => event.currentTarget.select()}
            onClick={(event) => event.currentTarget.select()}
          />
        </label>
      )}
    </>
  );
}
function expiry(duration: string, custom: Draft) {
  if (duration === "default") return;
  const now = new Date(),
    target = new Date(now);
  if (duration === "custom")
    target.setTime(parseInput(custom)?.getTime() ?? NaN);
  else if (duration === "1m" || duration === "6m" || duration === "1y") {
    const day = target.getDate();
    target.setMonth(
      target.getMonth() + (duration === "1y" ? 12 : parseInt(duration, 10)),
    );
    if (target.getDate() !== day) target.setDate(0);
  } else target.setDate(now.getDate() + Number(duration));
  if (!(target > now && target <= limitFor(now))) throw dateError;
  return target.toISOString();
}
function Create() {
  const { t, date, language } = useLocale();
  const [url, setUrl] = useState(""),
    [duration, setDuration] = useState("default"),
    [custom, setCustom] = useState<Draft>({ text: "", language });
  const [link, setLink] = useState<LinkData>(),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  async function submit(event: FormEvent) {
    event.preventDefault();
    if (busy) return;
    setError("");
    if (!/^https?:\/\/[^\s]+$/i.test(url.trim())) {
      setError("Informe um endereço completo com http:// ou https://.");
      return;
    }
    setBusy(true);
    try {
      const body = JSON.stringify({
        url: url.trim(),
        expires_at: expiry(duration, custom),
      });
      const res = await request(language, "", {
        method: "POST",
        body,
        headers: { "Content-Type": "application/json" },
      });
      setLink(await res.json());
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  if (link)
    return (
      <section className="panel space-y-5">
        <h2 className="text-xl font-bold flex items-center gap-2">
          <Check className="text-emerald-500" />
          {t("Seu link está pronto")}
        </h2>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <a
            className="inline-flex items-center max-w-full text-lg font-semibold text-(--accent) break-all"
            href={link.short_url}
          >
            {link.short_url}
          </a>
          <CopyButton value={link.short_url} name={t("Copiar link")} />
        </div>
        <p className="text-sm">
          {t("Válido até")} {date(link.expires_at)}
        </p>
        <div className="flex flex-wrap gap-3">
          <a className="button soft" href={"/manage/" + link.code}>
            {t("Gerenciar link")}
            <ArrowUpRight size={16} />
          </a>
          <a className="button soft" href="/links">
            {t("Meus links")}
          </a>
        </div>
        <a className="button primary w-full" href="/">
          {t("Encurtar outro link")}
        </a>
      </section>
    );
  return (
    <>
      <form noValidate className="panel" onSubmit={submit}>
        <label>
          <span>{t("URL original")}</span>
          <div className="relative">
            <Link2 className="absolute top-4 left-4 text-(--muted)" size={20} />
            <input
              className="pl-12"
              type="url"
              placeholder={t("https://exemplo.com/seu-link")}
              value={url}
              maxLength={4096}
              onChange={(e) => setUrl(e.target.value)}
            />
          </div>
        </label>
        <div className="grid sm:grid-cols-2 gap-5 mt-5 items-end">
          <label>
            <span>{t("Validade")}</span>
            <select
              value={duration}
              onChange={(e) => {
                setDuration(e.target.value);
                if (error === dateError) setError("");
              }}
            >
              <option value="1">{t("1 dia")}</option>
              <option value="7">{t("1 semana")}</option>
              <option value="1m">{t("1 mês")}</option>
              <option value="6m">{t("6 meses")}</option>
              <option value="1y">{t("1 ano")}</option>
              <option value="default">{t("2 anos")}</option>
              <option value="custom">{t("Personalizado")}</option>
            </select>
          </label>
          {duration === "custom" && (
            <CustomExpiry
              value={custom}
              invalid={error === dateError}
              onChange={(value) => {
                setCustom(value);
                if (error === dateError) setError("");
              }}
            />
          )}
          <button
            className={
              "primary h-13 text-base " +
              (duration === "custom" ? "sm:col-span-2" : "")
            }
            disabled={busy}
          >
            {busy ? t("Encurtando…") : t("Encurtar link")}
            <ArrowRight size={19} />
          </button>
        </div>
        {error && (
          <div id="create-error" role="alert">
            {t(error)}
          </div>
        )}
      </form>
      <ul className="grid sm:grid-cols-3 my-11 gap-6">
        {(
          [
            [
              CalendarClock,
              t("Prazo flexível"),
              t("Escolha quando o link expira, em até 2 anos."),
            ],
            [
              ChartNoAxesColumn,
              t("Contador de acessos"),
              t("Veja quantas vezes seu link foi usado."),
            ],
            [
              ShieldCheck,
              t("Gestão privada"),
              t("Seus links ficam na sua conta."),
            ],
          ] as const
        ).map(([Icon, title, body]) => (
          <li key={title} className="flex sm:block gap-4">
            <div className="soft rounded-xl w-fit h-fit p-2 mb-3">
              <Icon size={21} />
            </div>
            <div>
              <h2 className="font-semibold">{title}</h2>
              <p className="mt-1 text-sm leading-relaxed">{body}</p>
            </div>
          </li>
        ))}
      </ul>
    </>
  );
}
function Manage({ code }: { code: string }) {
  const { t, date, language } = useLocale();
  const [link, setLink] = useState<LinkData>(),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  const dialog = useRef<HTMLDialogElement>(null);
  async function load(remove = false) {
    setBusy(true);
    setError("");
    try {
      if (remove) {
        await request(language, "/" + code, { method: "DELETE" });
        setLink((old) => old && { ...old, status: "revoked" });
      } else setLink(await (await request(language, "/" + code, {})).json());
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void load();
  }, []);
  return (
    <section className="panel space-y-5">
      {link ? (
        <>
          <div className="flex flex-wrap gap-3 items-center justify-between">
            <strong className="break-all">{link.short_url}</strong>
            <span className="soft rounded-full py-1 px-3 text-sm">
              {
                {
                  active: t("Ativo"),
                  expired: t("Expirado"),
                  revoked: t("Invalidado"),
                }[link.status]
              }
            </span>
          </div>
          <div className="flex gap-3 flex-wrap">
            <CopyButton name={t("Copiar link")} value={link.short_url} />
            <button className="soft" disabled={busy} onClick={() => load()}>
              <RefreshCw size={16} />
              {t("Atualizar")}
            </button>
          </div>
          <dl className="grid sm:grid-cols-2 gap-5 text-sm">
            <div>
              <dt>{t("Acessos")}</dt>
              <dd className="font-bold text-3xl">{link.click_count}</dd>
            </div>
            <div>
              <dt>{t("Último acesso")}</dt>
              <dd>
                {link.last_accessed_at
                  ? date(link.last_accessed_at)
                  : t("Sem acessos")}
              </dd>
            </div>
            <div>
              <dt>{t("Criação")}</dt>
              <dd>{date(link.created_at)}</dd>
            </div>
            <div>
              <dt>{t("Expiração")}</dt>
              <dd>{date(link.expires_at)}</dd>
            </div>
            <div className="sm:col-span-2">
              <dt>{t("URL original")}</dt>
              <dd className="break-all">{link.url}</dd>
            </div>
          </dl>
          {link.status === "active" && (
            <button
              className="text-(--red) border"
              disabled={busy}
              onClick={() => dialog.current?.showModal()}
            >
              {t("Invalidar link")}
            </button>
          )}
          <dialog
            ref={dialog}
            className="panel m-auto max-w-sm text-(--ink) backdrop:bg-black/50"
          >
            <h2 className="font-bold text-lg">{t("Invalidar para sempre?")}</h2>
            <p className="my-4">
              {t("O link deixará de funcionar e não poderá ser reativado.")}
            </p>
            <button
              className="soft mb-2 sm:mr-2"
              onClick={() => dialog.current?.close()}
            >
              {t("Cancelar")}
            </button>
            <button
              className="bg-red-700 text-white"
              onClick={() => {
                dialog.current?.close();
                void load(true);
              }}
            >
              {t("Confirmar invalidação")}
            </button>
          </dialog>
        </>
      ) : (
        busy && <p>{t("Carregando…")}</p>
      )}
      {error && <div role="alert">{t(error)}</div>}
    </section>
  );
}
function Links() {
  const { t, language } = useLocale();
  const [revision, refresh] = useState(0);
  const [page, setPage] = useState(1);
  const [data, setData] = useState<{ links: LinkData[]; has_more: boolean }>();
  const [error, setError] = useState("");
  useEffect(() => {
    let current = true;
    setError("");
    void (async () => {
      try {
        const res = await request(language, "?page=" + page, {});
        const body = await res.json();
        if (!current) return;
        if (page > 1 && body.links.length === 0) setPage(page - 1);
        else setData(body);
      } catch (e) {
        if (current) setError(message(e));
      }
    })();
    return () => {
      current = false;
    };
  }, [page, revision]);
  function changePage(next: number) {
    setData(undefined);
    setPage(next);
  }
  async function remove(codes: string[]) {
    try {
      await request(language, "", {
        method: "DELETE",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ codes }),
      });
    } catch (e) {
      throw message(e);
    }
    setData(undefined);
    refresh((n) => n + 1);
  }
  return (
    <section className="panel space-y-4">
      {data?.links.length === 0 && <p>{t("Você ainda não criou links.")}</p>}
      {data && data.links.length > 0 && (
        <LinksTable key={page} links={data.links} remove={remove} />
      )}
      {data && (page > 1 || data.has_more) && (
        <div className="flex flex-wrap gap-3 justify-between">
          <button
            type="button"
            className="soft"
            disabled={page === 1}
            onClick={() => changePage(page - 1)}
          >
            {t("Anteriores")}
          </button>
          <button
            type="button"
            className="soft"
            disabled={!data.has_more}
            onClick={() => changePage(page + 1)}
          >
            {t("Próximos")}
          </button>
        </div>
      )}
      {error && <div role="alert">{t(error)}</div>}
      <a className="button primary w-full" href="/">
        {t("Encurtar outro link")}
      </a>
    </section>
  );
}
export default function App() {
  const legal = pages.find((page) => page.path === location.pathname);
  const [lang, setLang] = useState<Language>(() =>
    localStorage.getItem("language") === "en" ? "en" : "pt-BR",
  );
  useEffect(() => {
    document.documentElement.lang = lang;
    document.title = legal
      ? "12e.link · " + legal[lang].title
      : lang === "en"
        ? "12e.link · Shorten links"
        : "12e.link · Encurtar links";
    localStorage.setItem("language", lang);
  }, [lang, legal]);
  return (
    <LanguageContext.Provider value={lang}>
      <Page legal={legal} lang={lang} change={setLang} />
    </LanguageContext.Provider>
  );
}
// undefined: ainda carregando ou sem provedor configurado (404). null: sem sessão.
type User = { name: string; email: string } | null | undefined;
function useUser() {
  const [user, setUser] = useState<User>();
  useEffect(() => {
    void (async () => {
      try {
        const res = await fetch("/api/v1/me");
        if (res.ok) setUser(await res.json());
        else if (res.status === 401) setUser(null);
      } catch {
        // Sem conexão o formulário continua visível e mostra o erro ao enviar.
      }
    })();
  }, []);
  return [user, setUser] as const;
}
function Account({ user, leave }: { user: User; leave: () => void }) {
  const { t } = useLocale();
  async function logout() {
    const res = await fetch("/auth/logout", { method: "POST" });
    if (!res.ok) return;
    const { end_session_url } = await res.json();
    if (end_session_url) location.assign(end_session_url);
    else leave();
  }
  if (user === undefined) return null;
  if (user === null)
    return (
      <a className="button shrink-0 bg-white/10 px-3!" href="/auth/login">
        {t("Entrar")}
      </a>
    );
  return (
    <>
      <span className="text-sm max-w-32 truncate">
        {user.name || user.email}
      </span>
      <button
        type="button"
        className="shrink-0 bg-white/10 px-3!"
        onClick={logout}
        aria-label={t("Sair")}
        title={t("Sair")}
      >
        <LogOut size={20} aria-hidden="true" />
      </button>
    </>
  );
}
function ExcluirConta({ aoExcluir }: { aoExcluir: () => void }) {
  const { t, language } = useLocale();
  const [enviando, setEnviando] = useState(false);
  const [falhou, setFalhou] = useState(false);
  async function excluir() {
    if (enviando) return;
    setEnviando(true);
    setFalhou(false);
    try {
      const resposta = await fetch("/api/v1/me", {
        method: "DELETE",
        headers: { "Accept-Language": language },
      });
      if (resposta.status === 204) aoExcluir();
      else setFalhou(true);
    } catch {
      setFalhou(true);
    } finally {
      setEnviando(false);
    }
  }
  return (
    <section className="mt-6 space-y-2 text-center">
      <ConfirmarExclusao enviando={enviando} aoConfirmar={excluir} />
      {falhou && (
        <p role="alert">
          {t("Não foi possível excluir a conta. Tente novamente.")}
        </p>
      )}
    </section>
  );
}
function Invite() {
  const { t } = useLocale();
  return (
    <section className="panel space-y-4 text-center">
      <p>{t("Entre com a sua conta para criar e gerenciar links.")}</p>
      <a className="button primary w-full" href="/auth/login">
        {t("Entrar para continuar")}
      </a>
    </section>
  );
}
function Page({
  legal,
  lang,
  change,
}: {
  legal?: (typeof pages)[number];
  lang: Language;
  change: (lang: Language) => void;
}) {
  const { t } = useLocale();
  const [user, setUser] = useUser();
  const code = location.pathname.match(/^\/manage\/([a-zA-Z0-9]{8})$/)?.[1];
  const listing = location.pathname === "/links";
  const [dark, setDark] = useState(
    () => localStorage.getItem("theme") === "dark",
  );
  useEffect(() => {
    document.documentElement.classList.toggle("dark", dark);
    localStorage.setItem("theme", dark ? "dark" : "light");
  }, [dark]);
  return (
    <>
      <header className="pb-31">
        <nav className="flex flex-wrap items-center justify-between gap-3 max-w-[112rem] mx-auto p-3 sm:p-6 lg:px-10">
          <a
            href="/"
            className="inline-flex items-center gap-2 text-xl tracking-tight font-bold"
          >
            <img src={simbolo} width="36" height="36" alt="" />
            12e.link
          </a>
          <div className="flex flex-wrap items-center justify-end gap-2 ml-auto">
            <button
              type="button"
              className="bg-white/10 px-3!"
              aria-label={lang === "en" ? "Português" : "English"}
              onClick={() => change(lang === "en" ? "pt-BR" : "en")}
            >
              {lang === "en" ? "PT" : "EN"}
            </button>
            <button
              className="bg-white/10 p-3!"
              aria-label={t("Alternar tema")}
              onClick={() => setDark(!dark)}
            >
              {dark ? <Sun size={20} /> : <Moon size={20} />}
            </button>
          </div>
          <div className="flex min-w-0 items-center justify-end gap-2 max-sm:w-full empty:hidden">
            {user && !listing && (
              <a className="button shrink-0 bg-white/10 px-3!" href="/links">
                {t("Meus links")}
              </a>
            )}
            <Account user={user} leave={() => setUser(null)} />
          </div>
        </nav>
        <div className="text-center px-4 mt-5 sm:mt-12">
          <h1 className="font-bold text-balance text-4xl sm:text-6xl tracking-tight">
            {legal ? (
              legal[lang].title
            ) : listing ? (
              t("Meus links")
            ) : code ? (
              t("Gerenciar link")
            ) : (
              <>
                {t("Encurte seu")} <span className="text-(--gold)">link.</span>
              </>
            )}
          </h1>
          {!legal && (
            <p className="mt-4 sm:text-lg">
              {code
                ? t("Confira os acessos e a validade do seu endereço.")
                : t("Crie e compartilhe links curtos com a sua conta.")}
            </p>
          )}
        </div>
      </header>
      <main
        className={`${listing && user ? "max-w-[112rem]" : legal ? "max-w-4xl" : "max-w-5xl"} mx-auto px-2 sm:px-6 lg:px-10 relative -mt-17 pb-8`}
      >
        {new URLSearchParams(location.search).get("login") === "erro" && (
          <div role="alert" className="panel mb-4">
            {t("Não foi possível entrar. Tente novamente.")}
          </div>
        )}
        {legal ? (
          <LegalArticle page={legal} lang={lang} />
        ) : user === null ? (
          <Invite />
        ) : listing ? (
          <Links />
        ) : code ? (
          <Manage code={code} />
        ) : (
          <Create />
        )}
        {!legal && user && <ExcluirConta aoExcluir={() => setUser(null)} />}
      </main>
      <footer className="text-center text-sm px-5 pb-8 text-(--muted)">
        <div className="mb-4">
          <LegalLinks lang={lang} />
        </div>
        <code className="font-semibold">0x12E</code>{" "}
        {t(
          "é o valor em hexadecimal de HTTP 302, o código de redirecionamento.",
        )}
      </footer>
    </>
  );
}
