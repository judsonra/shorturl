import type { Language } from "./i18n";

const controlador = "[NOME DO RESPONSÁVEL]";
const abuso = "abuse@trimroster.com";

type DocumentText = {
  title: string;
  sections: [string, string][];
  contact: string;
};

type LegalPage = {
  path: string;
  email: string;
} & Record<Language, DocumentText>;

export const pages: LegalPage[] = [
  {
    path: "/privacy",
    email: "privacidade@trimroster.com",
    "pt-BR": {
      title: "Política de privacidade",
      sections: [
        [
          "Quem trata seus dados",
          `${controlador} é o controlador dos dados pessoais no 12e.link. O serviço não exibe anúncios.`,
        ],
        [
          "Quando você abre um link",
          "Qualquer pessoa com o código pode acessar o destino de um link ativo. Contamos os redirecionamentos e registramos a data e a hora do último acesso. O site de destino recebe a conexão do seu navegador e segue sua própria política.",
        ],
        [
          "Limites de uso",
          "Para conter abusos, contamos pedidos por minuto, por rede e, nas operações de gestão e criação, por conta. Usamos um hash da operação com o IPv4, o prefixo IPv6 /64 ou o identificador da conta. Os registros de cota por IP permanecem por cerca de uma hora após o último uso.",
        ],
        [
          "Login e cookies",
          "Para criar e gerenciar links, você entra com Google, Microsoft ou GitHub via Zitadel. Usamos um cookie de login por até 10 minutos para validar o retorno e outro de sessão por até 7 dias. No banco, a sessão contém o hash do token, a validade, o identificador da conta, o nome e o e-mail fornecidos pelo provedor. Sair encerra a sessão local atual.",
        ],
        [
          "Preferências no navegador",
          "Idioma e tema ficam no armazenamento local do navegador (localStorage) até você alterá-los ou limpar os dados do site.",
        ],
        [
          "Seus links",
          "Guardamos o código, a URL de destino, o identificador do titular, as datas de criação, vencimento e eventual invalidação e os dados de acesso descritos acima. O link vale por até dois anos. Vencer ou invalidar um link interrompe o redirecionamento sem apagar o destino.",
        ],
        [
          "Infraestrutura e segurança",
          "Usamos Oracle Cloud para hospedagem e Cloudflare para DNS. Quando há chave configurada, enviamos a URL completa ao Google Safe Browsing na criação e nas revisões horárias dos links ativos para detectar phishing e malware. Evite incluir dados pessoais ou confidenciais na URL.",
        ],
        [
          "Bases legais e outros países",
          "Tratamos os dados da conta e dos links para prestar o serviço que você pede (execução de contrato). Os limites de uso, os bloqueios e a checagem de destinos se apoiam no legítimo interesse de prevenir abusos e proteger visitantes. Os fornecedores citados podem tratar dados em outros países.",
        ],
        [
          "Excluir conta",
          "Após entrar, selecione Excluir conta e confirme. Isso encerra todas as sessões locais, apaga as cotas da conta e remove os destinos e o vínculo com o titular de todos os links. Mantemos os códigos e dados técnicos para evitar reutilização. Bloqueios mantêm o identificador e a data do bloqueio. A conta no provedor continua existindo. Os backups são mantidos por 14 dias.",
        ],
        [
          "LGPD e GDPR",
          "Conforme a lei aplicável, você pode pedir confirmação, acesso, correção, portabilidade, exclusão e informações sobre compartilhamento. Pode solicitar anonimização, bloqueio ou restrição, se opor ao tratamento, pedir revisão de decisões automatizadas e reclamar à ANPD ou à autoridade competente. Quando houver consentimento, você pode retirá-lo e perguntar sobre as consequências de recusá-lo.",
        ],
        [
          "CCPA",
          "Quando aplicável, você pode saber quais dados coletamos, suas fontes, usos e destinatários, pedir cópia, correção ou exclusão, recusar a venda ou o compartilhamento para publicidade comportamental e limitar o uso e a divulgação de dados sensíveis. Você tem direito a exercer esses direitos sem discriminação.",
        ],
      ],
      contact:
        "Para exercer seus direitos ou tirar dúvidas sobre dados pessoais, escreva para",
    },
    en: {
      title: "Privacy policy",
      sections: [
        [
          "Who handles your data",
          `${controlador} is the data controller for 12e.link. The service displays no ads.`,
        ],
        [
          "When you open a link",
          "Anyone with the code can access the destination of an active link. We count redirects and record the date and time of the last visit. Your browser connects to the destination site, which has its own privacy policy.",
        ],
        [
          "Usage limits",
          "To prevent abuse, we count requests per minute by network and, for link creation and management, by account. We hash the operation together with the IPv4 address, IPv6 /64 prefix or account ID. IP quota records remain for about an hour after last use.",
        ],
        [
          "Sign-in and cookies",
          "To create and manage links, sign in with Google, Microsoft or GitHub through Zitadel. We use a login cookie for up to 10 minutes to verify the callback and a session cookie for up to 7 days. The session record contains a hash of the token, its expiry and the account ID, name and email supplied by the provider. Signing out ends the current local session.",
        ],
        [
          "Browser preferences",
          "Language and theme stay in your browser’s localStorage until you change them or clear site data.",
        ],
        [
          "Your links",
          "We store the code, destination URL, owner ID, creation and expiry dates, revocation date if applicable and the visit data described above. Links last up to two years. Expiry or revocation stops redirects without erasing the destination.",
        ],
        [
          "Infrastructure and security",
          "We use Oracle Cloud for hosting and Cloudflare for DNS. When an API key is configured, we send the full destination URL to Google Safe Browsing at creation and during hourly checks of active links to detect phishing and malware. Keep personal or confidential information out of URLs.",
        ],
        [
          "Legal bases and other countries",
          "We process account and link data to provide the service you request (performance of a contract). Usage limits, blocks and destination checks rely on our legitimate interest in preventing abuse and protecting visitors. The providers named here may process data in other countries.",
        ],
        [
          "Account deletion",
          "Sign in, select Delete account and confirm. This ends all local sessions, deletes account quotas and removes destinations and owner associations from all your links. We retain codes and technical records to prevent reuse. Block records retain the account ID and date. Your provider account remains in place. Backups are kept for 14 days.",
        ],
        [
          "LGPD and GDPR",
          "Depending on the applicable law, you may request confirmation, access, correction, portability, erasure and information about sharing. You may request anonymization, blocking or restriction, object to processing, seek review of automated decisions and complain to the ANPD or the relevant authority. Where consent applies, you may withdraw it and ask about the consequences of refusing it.",
        ],
        [
          "CCPA",
          "Where applicable, you may learn what we collect, its sources, uses and recipients, request a copy, correction or deletion, opt out of sale or sharing for cross-context behavioral advertising and limit the use and disclosure of sensitive information. You have the right to exercise these rights without discrimination.",
        ],
      ],
      contact:
        "For personal data questions or requests to exercise your rights, email",
    },
  },
  {
    path: "/terms",
    email: abuso,
    "pt-BR": {
      title: "Termos de uso",
      sections: [
        [
          "Quem pode criar links",
          "Você precisa ter pelo menos 18 anos e entrar com sua conta para criar ou gerenciar links. Você é responsável pelos destinos que compartilha.",
        ],
        [
          "Usos proibidos",
          "Não use o 12e.link para phishing, distribuição de malware, spam ou divulgação de conteúdo ilegal. Não tente contornar os limites do serviço.",
        ],
        [
          "Bloqueios",
          "Podemos invalidar links abusivos e bloquear contas. O bloqueio encerra as sessões e desativa todos os links da conta.",
        ],
        [
          "Disponibilidade e riscos",
          "Oferecemos o serviço sem garantia de disponibilidade contínua ou de segurança dos destinos, respeitados os direitos previstos em lei. Links podem vencer ou ser invalidados.",
        ],
      ],
      contact: "Para denunciar abuso, envie o link curto e o motivo para",
    },
    en: {
      title: "Terms of use",
      sections: [
        [
          "Who can create links",
          "You must be at least 18 years old and sign in to create or manage links. You are responsible for the destinations you share.",
        ],
        [
          "Prohibited uses",
          "Do not use 12e.link for phishing, malware distribution, spam or illegal content. Do not bypass usage limits.",
        ],
        [
          "Enforcement",
          "We may disable abusive links and block accounts. Blocking ends sessions and disables every link on the account.",
        ],
        [
          "Availability and risks",
          "We provide the service without guarantees of continuous availability or destination safety. Your statutory rights remain in effect. Links can expire or be disabled.",
        ],
      ],
      contact: "To report abuse, send the short link and the reason to",
    },
  },
  {
    path: "/abuse",
    email: abuso,
    "pt-BR": {
      title: "Denunciar abuso",
      sections: [
        [
          "Não abra o link suspeito",
          "Copie o endereço curto completo do 12e.link sem acessá-lo. Informe o motivo da denúncia, como phishing, malware, spam ou conteúdo ilegal.",
        ],
        [
          "O que enviar",
          "Descreva onde encontrou o link. Omita senhas, documentos e dados pessoais desnecessários. Podemos invalidar o link e bloquear a conta responsável.",
        ],
      ],
      contact: "Envie a denúncia por e-mail para",
    },
    en: {
      title: "Report abuse",
      sections: [
        [
          "Do not open a suspicious link",
          "Copy the full 12e.link short URL without visiting it. Include the reason for your report, such as phishing, malware, spam or illegal content.",
        ],
        [
          "What to send",
          "Describe where you found the link. Leave out passwords, identity documents and unnecessary personal data. We may disable the link and block the responsible account.",
        ],
      ],
      contact: "Email your report to",
    },
  },
];

export function LegalLinks({ lang }: { lang: Language }) {
  return (
    <ul className="flex flex-wrap justify-center gap-x-5 gap-y-2 text-sm font-medium text-(--accent)">
      {pages.map((page) => (
        <li key={page.path}>
          <a
            href={page.path}
            className="underline underline-offset-4"
            aria-current={location.pathname === page.path ? "page" : undefined}
          >
            {page[lang].title}
          </a>
        </li>
      ))}
    </ul>
  );
}

export function LegalArticle({
  page,
  lang,
}: {
  page: LegalPage;
  lang: Language;
}) {
  const { sections, contact } = page[lang];
  return (
    <article className="panel space-y-6 leading-relaxed wrap-anywhere">
      {sections.map(([heading, body]) => (
        <section key={heading}>
          <h2 className="text-lg font-bold mb-1">{heading}</h2>
          <p>{body}</p>
        </section>
      ))}
      <p className="rounded-xl bg-(--tint) p-4">
        {contact}{" "}
        <a
          className="text-(--accent) font-semibold underline"
          href={"mailto:" + page.email}
        >
          {page.email}
        </a>
      </p>
    </article>
  );
}
