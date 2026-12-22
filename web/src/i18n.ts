import { formatDateTime } from "./dates";
import { createContext, useContext } from "react";
export type Language = "pt-BR" | "en";
export const LanguageContext = createContext<Language>("pt-BR");
const english: Record<string, string> = {
  "é o valor em hexadecimal de HTTP 302, o código de redirecionamento.":
    "is hexadecimal for HTTP 302, the redirect status code.",
  "Copiado!": "Copied!",
  "Copie o endereço abaixo": "Copy the address below",
  "Seu link está pronto": "Your link is ready",
  "Copiar link": "Copy link",
  "Válido até": "Valid until",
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
  Aplicar: "Apply",
  "Abrir seletor": "Open picker",
  "Fechar seletor": "Close picker",
  Dia: "Day",
  Mês: "Month",
  Ano: "Year",
  Hora: "Hour",
  Minuto: "Minute",
  "dd/mm/aaaa hh:mm": "mm/dd/yyyy hh:mm",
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
  Ativo: "Active",
  Inativo: "Inactive",
  "Link curto": "Short link",
  Situação: "Status",
  Selecionar: "Select",
  "Excluir link": "Delete link",
  "Excluir links": "Delete links",
  "Excluir selecionados": "Delete selected",
  "Confirmar exclusão": "Confirm deletion",
  "Os links deixarão de funcionar e os destinos serão apagados. Essa ação é irreversível.":
    "The links will stop working and their destinations will be erased. This cannot be undone.",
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
  "Meus links": "My links",
  "Seus links ficam na sua conta.": "Your links stay in your account.",
  "Você ainda não criou links.": "You have not created any links yet.",
  Anteriores: "Previous",
  "Próximos": "Next",
  "Entre com a sua conta para criar e gerenciar links.":
    "Sign in with your account to create and manage links.",
  "Entrar para continuar": "Sign in to continue",
  "Pedido recusado.": "Request refused.",
  "Digite EXCLUIR para confirmar": "Type DELETE to confirm",
  "Excluir definitivamente": "Delete permanently",
  "Excluir conta": "Delete account",
  "Excluir sua conta do ShortURL? Todos os seus links deixarão de funcionar, os destinos serão apagados e todas as sessões serão encerradas. Essa ação é irreversível.":
    "Delete your ShortURL account? All your links will stop working, their destinations will be erased and all sessions will end. This cannot be undone.",
  "Não foi possível excluir a conta. Tente novamente.":
    "Couldn’t delete your account. Please try again.",
  Sair: "Sign out",
  "Não foi possível entrar. Tente novamente.":
    "We couldn’t sign you in. Please try again.",
  "Entre para continuar.": "Sign in to continue.",
  "Encurte seu": "Shorten your",
  "Confira os acessos e a validade do seu endereço.":
    "Check your link’s clicks and expiration date.",
  "Crie e compartilhe links curtos com a sua conta.":
    "Create and share short links with your account.",
  "Confira sua conexão e tente novamente.":
    "Check your connection and try again.",
  "Não foi possível concluir. Tente novamente.":
    "Something went wrong. Please try again.",
  "Escolha uma data futura de até 2 anos.":
    "Choose a future date within 2 years.",
  "Informe um endereço completo com http:// ou https://.":
    "Enter a full address starting with http:// or https://.",
  "URL ou validade inválida.": "Invalid URL or expiration date.",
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
    date: (iso: string) => formatDateTime(new Date(iso), language),
  };
}
