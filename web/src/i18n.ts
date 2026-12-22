import { createContext, useContext } from "react";
export type Language = "pt-BR" | "en";
export const LanguageContext = createContext<Language>("pt-BR");
const english: Record<string, string> = {
  "Copiado!": "Copied!",
  "Copie o endereço abaixo": "Copy the address below",
  "Seu link está pronto": "Your link is ready",
  "Copiar link": "Copy link",
  "Válido até": "Valid until",
  "Guarde seu link de gestão": "Save your private management link",
  "Só quem possui esse endereço privado pode ver os acessos e invalidar o link. Se perder a chave, não será possível recuperá-la.":
    "Anyone with this private address can view clicks and disable the link. A lost key cannot be recovered.",
  "Copiar gestão": "Copy private link",
  "Gerenciar link": "Manage link",
  "Encurtar outro link": "Shorten another link",
  "URL original": "Original URL",
  "https://exemplo.com/seu-link": "https://example.com/your-link",
  Validade: "Validity",
  "1 dia": "1 day",
  "1 semana": "1 week",
  "1 mês": "1 month",
  "6 meses": "6 months",
  "1 ano": "1 year",
  "2 anos": "2 years",
  Personalizado: "Custom",
  "Data e hora": "Date and time",
  "Encurtando…": "Shortening…",
  "Encurtar link": "Shorten link",
  "Prazo flexível": "Flexible expiry",
  "Escolha quando o link expira, em até 2 anos.":
    "Choose when your link expires, up to 2 years from now.",
  "Contador de acessos": "Click counter",
  "Veja quantas vezes seu link foi usado.":
    "See how many times your link was used.",
  "Gestão privada": "Private management",
  "Use sua chave para desativar o link.": "Use your key to disable the link.",
  Ativo: "Active",
  Expirado: "Expired",
  Invalidado: "Disabled",
  Atualizar: "Refresh",
  Acessos: "Clicks",
  "Último acesso": "Last click",
  "Sem acessos": "No clicks yet",
  Criação: "Created",
  Expiração: "Expires",
  "Invalidar link": "Disable link",
  "Invalidar para sempre?": "Disable permanently?",
  "O link deixará de funcionar e não poderá ser reativado.":
    "This link will stop working and cannot be reactivated.",
  Cancelar: "Cancel",
  "Confirmar invalidação": "Confirm deactivation",
  "Carregando…": "Loading…",
  "Alternar tema": "Toggle theme",
  Entrar: "Sign in",
  Sair: "Sign out",
  "Não foi possível entrar. Tente novamente.":
    "We couldn’t sign you in. Please try again.",
  "Entre para continuar.": "Sign in to continue.",
  "Encurte seu": "Shorten your",
  "Confira os acessos e a validade do seu endereço.":
    "Check your link’s clicks and expiration date.",
  "Crie e compartilhe links curtos com a sua conta.":
    "Create and share short links with your account.",
  "Entre com a sua conta para criar links curtos.":
    "Sign in with your account to create short links.",
  "Entrar para encurtar": "Sign in to shorten",
  "Confira sua conexão e tente novamente.":
    "Check your connection and try again.",
  "Não foi possível concluir. Tente novamente.":
    "Something went wrong. Please try again.",
  "Escolha uma data futura de até 2 anos.":
    "Choose a future date within 2 years.",
  "Informe um endereço completo com http:// ou https://.":
    "Enter a full address starting with http:// or https://.",
  "Abra o link privado completo, incluindo a chave.":
    "Open the full private link, including the key.",
  "URL ou validade inválida.": "Invalid URL or expiration date.",
  "Chave de gestão inválida.": "Invalid management key.",
  "Link não encontrado.": "Link not found.",
  "Link expirado ou invalidado.": "Link expired or disabled.",
  "Limite atingido. Tente no próximo minuto.":
    "Rate limit reached. Try again in a minute.",
  "Serviço indisponível.": "Service unavailable.",
};
// Keep API errors translatable when the user changes language in place.
const portuguese = new Map(Object.entries(english).map(([pt, en]) => [en, pt]));
export function useLocale() {
  const language = useContext(LanguageContext);
  return {
    language,
    t: (text: string) =>
      language === "en"
        ? (english[text] ?? text)
        : (portuguese.get(text) ?? text),
    date: (iso: string) =>
      new Date(iso).toLocaleString(language === "en" ? "en-US" : language, {
        dateStyle: "short",
        timeStyle: "short",
      }),
  };
}
