# 12e.link

[Português](#portugues) · [English](#english)

<a id="portugues"></a>
## Português

O nome **12e.link** vem de `0x12E`, a representação hexadecimal de 302, o código HTTP que redireciona quem abre um link curto. A seta do logotipo e o ícone da aba usam o mesmo SVG local. Os temas claro e escuro combinam verde-petróleo e amarelo com a fonte do sistema, sem carregar recursos externos.

O 12e.link reúne o backend Go e o frontend React com Tailwind em um único container. Os links e contadores ficam no PostgreSQL. Use EN para mudar o idioma e PT para voltar. A escolha fica salva neste navegador.

Crie links de até dois anos. Em **Meus links**, a tabela vira uma lista em telas estreitas. Clique na linha ou use Tab e Enter no link curto para abrir a gestão. Invalidar interrompe o redirecionamento e mantém o link na tabela.

Para excluir, use a lixeira da linha ou selecione vários links da mesma página. Você pode cancelar ou confirmar após 7 segundos. A exclusão é irreversível. O link sai da lista, perde o destino e o vínculo com a conta. O código fica reservado e responde 410.

As datas seguem o idioma do site e o fuso horário do dispositivo. Em **Personalizado**, digite `dd/mm/aaaa hh:mm` em português ou `mm/dd/yyyy hh:mm` em inglês, com hora de 00 a 23. Também é possível abrir o seletor pelo botão de calendário e usar o toque ou o teclado. Trocar de idioma preserva o vencimento.

### Páginas públicas e denúncias

O rodapé dá acesso a `/privacy` (privacidade e cookies), `/terms` (termos de uso) e `/abuse` (denúncia de abuso) sem login, em português e inglês. As rotas não têm o formato de um código de oito caracteres. Antes da publicação, preencha a constante `controlador` em `web/src/Legal.tsx` e valide os textos, inclusive a idade mínima proposta de 18 anos, com assessoria jurídica.

Para questões sobre dados pessoais, escreva para privacidade@trimroster.com. Para denunciar, envie o link curto e o motivo para abuse@trimroster.com sem abrir o destino. O atalho abre o aplicativo de e-mail. O site não envia a mensagem.

Ao receber uma denúncia, confira o domínio e o código e avalie as evidências. Para invalidar apenas o link, use `docker compose exec shorturl /app/shorturl revoke CODIGO`. Se o abuso justificar bloquear o titular, use `docker compose exec shorturl /app/shorturl block CODIGO`. O bloqueio encerra todas as sessões e invalida todos os links da conta. Para links sem titular, use apenas `revoke`.

### Checagem de destinos

Para uso não comercial, habilite a API Google Safe Browsing e forneça
`SAFE_BROWSING_API_KEY` ao processo do servidor por variável de ambiente.
Sem chave, o servidor registra um aviso e desativa a checagem. O login
continua obrigatório para criar links.

A Lookup API v4 recebe a URL completa, inclusive parâmetros, na criação e
nas revisões. Considere esse compartilhamento ao informar a política de
privacidade. A aplicação não registra a chave nem os destinos nos logs.
Os testes usam um servidor falso.

- Antes de salvar, a aplicação consulta as listas de phishing e malware.
  Um resultado positivo gera 403 com mensagem genérica no idioma solicitado.
  Falha, resposta inválida ou demora superior a três segundos gera 503.
- A cada hora, cada réplica revê os links ativos em lotes de até 500.
  Uma falha interrompe a rodada até o próximo ciclo. Dimensione a cota da
  API considerando todas as réplicas.
- Links listados são invalidados permanentemente pelo campo `revoked_at`
  e passam a responder 410. Não há migração. A abertura do link não faz
  consulta externa.

### Teste local

Com Docker e Compose disponíveis, rode `make dev` e abra http://localhost:8080. O PostgreSQL local mantém os dados no volume Docker `shorturl-dev_pgdata` entre reinícios e recriações. O Compose de desenvolvimento não usa a rede de produção.

Para desenvolver fora dos containers, instale Go 1.26, Node 22.13+, npm, Python 3 e Vegeta (`go install github.com/tsenart/vegeta/v12@v12.13.0`). Execute `make install` e depois `make quality`. O usuário precisa de acesso ao Docker para o Testcontainers. `make build` gera reports/shorturl com o frontend incorporado. O build do frontend deve preceder go build.

Criar um link exige login, então o teste local precisa de um provedor OpenID Connect configurado (veja Login). Os testes automatizados usam um provedor falso.

### Contrato HTTP

O prazo padrão e máximo é dois anos. O vencimento bloqueia o redirecionamento e preserva os dados. Envie `Accept-Language: en` ou `pt-BR` para escolher o idioma das mensagens de erro. Sem preferência compatível, o serviço usa português. O cabeçalho `Content-Language` identifica o idioma da mensagem. Os nomes dos campos JSON são estáveis.

| Método e rota | Comportamento |
|---|---|
| POST /api/v1/urls | Recebe url e expires_at opcional em RFC 3339. Retorna 201 com short_url e dados do link. |
| GET /api/v1/urls?page=N | Lista os links da conta, 20 por página, do mais novo para o mais antigo. Retorna links e has_more. |
| GET /{code} | Incrementa e retorna 302 sem cache. Conta redirecionamentos incluindo robôs, sem deduplicação. |
| HEAD /{code} | Consulta o destino sem incrementar. |
| DELETE /api/v1/urls | Exige sessão e Origin do serviço. Envie `{"codes":["AbCd1234"]}` com 1 a 20 códigos válidos. Exclui apenas os da conta e retorna 204, inclusive se nenhum corresponder. Lote inválido retorna 400. |
| GET /api/v1/urls/{code} | Dados privados incluindo click_count, created_at, expires_at, last_accessed_at e status. |
| DELETE /api/v1/urls/{code} | Invalida permanentemente e retorna 204. Aceita repetição. |
| DELETE /api/v1/me | Exclui a própria conta e retorna 204. Exige sessão válida e Origin igual a PUBLIC_BASE_URL. |
| GET /health/live, /health/ready, /metrics | Porta interna 9090. |

Criação, lista e gestão usam o cookie de sessão do login. Sem sessão a resposta é 401; um código de outra conta responde 404, como um código ausente; pedido vindo de outra origem responde 403. Envie JSON, por exemplo `{"url":"https://example.org/doc"}`. Validação inválida retorna 400, código ausente 404, inativo 410, cota atingida 429 e indisponibilidade 503. A criação nunca consulta o destino. Domínios com acento são aceitos e o redirecionamento usa a forma ASCII equivalente. Portas fora de 1 a 65535 são recusadas. Os filtros de endereços literais não verificam resolução DNS nem reputação de sites.

### Login

O login usa OpenID Connect com PKCE. Os provedores sociais são configurados no provedor de identidade, não no ShortURL. Defina `OIDC_ISSUER` e `OIDC_CLIENT_ID`; `OIDC_CLIENT_SECRET` só é necessário para clientes confidenciais e `OIDC_ORG_ID` restringe o login a uma organização do Zitadel. Cadastre `PUBLIC_BASE_URL/auth/callback` como retorno e `PUBLIC_BASE_URL/` como destino após a saída. Criar e gerenciar links exige login, com cota por rede e por conta; o redirecionamento é público. Sem `OIDC_ISSUER` ninguém cria links, inclusive no ambiente local. Para bloquear quem abusou, rode `docker compose exec shorturl /app/shorturl block CODIGO`: a conta do link perde as sessões e todos os links. Links criados antes desta versão não têm conta e usam `revoke`. A sessão dura 7 dias e o banco guarda apenas o hash do seu identificador.

Para aplicar a marca do ShortURL na tela de login do Zitadel, use o [playbook do Ansible](deploy/ansible/README.md).

### Exclusão da conta e retenção

Depois de entrar, escolha **Excluir conta** e confirme o primeiro aviso. Leia o aviso novamente e digite **EXCLUIR** em português ou **DELETE** em inglês, em maiúsculas e sem espaços. Só então o botão **Excluir definitivamente** fica disponível. Cancelar em qualquer etapa mantém a conta e os links.

A operação é irreversível. O ShortURL encerra todas as sessões locais, apaga as cotas da conta e remove os destinos e a identificação do titular de todos os links, inclusive os vencidos ou invalidados. Os códigos e os dados técnicos dos links permanecem para impedir reutilização. Os links passam a responder 410. A conta no provedor de identidade continua existindo. Um novo login começa sem os links antigos.

A API recusa origem ausente ou diferente (403) e sessão ausente, vencida ou de conta bloqueada (401). A exclusão não remove bloqueios. A cota por IP é mantida por cerca de 1 hora após o último uso. Os backups têm retenção de 14 dias.

Não há migração. Antes da atualização, o proprietário do banco deve conceder as permissões adicionais com `GRANT UPDATE (original_url, owner_subject) ON urls TO shorturl_app;`.

### Operação

Consulte [implantação](docs/deployment.md) para Caddy, PostgreSQL, Prometheus e Grafana. Use o comando interno `docker compose exec shorturl /app/shorturl revoke CODIGO` somente com autorização de invalidação. O serviço mantém histórico e não reutiliza códigos. Trocar PUBLIC_BASE_URL não preserva a acessibilidade do domínio anterior.

O limite por endereço de origem usa janelas de minuto no PostgreSQL compartilhado. Cada IPv4 tem sua cota e endereços IPv6 do mesmo /64 dividem uma única cota. Caminhos que não têm o formato de um código, como /favicon.ico, recebem 404 sem consumir a cota. O proxy confiável é resolvido na inicialização. Recrie as réplicas se o IP do Caddy mudar. A porta de métricas é acessível aos membros da rede Docker, que devem ser confiáveis.

### Escalonamento horizontal

Com o ambiente de produção preparado, `docker compose up -d --scale shorturl=3 shorturl` solicita três réplicas no mesmo host. Confira com `docker compose ps shorturl`. Para voltar a uma, use `--scale shorturl=1`. O Compose de desenvolvimento publica uma porta fixa e deve usar uma única réplica.

O exemplo do Caddy consulta o DNS do Docker a cada 10 segundos e alterna as requisições entre os IPs. O Prometheus redescobre as réplicas a cada 15 segundos. Todas compartilham o contador, a invalidação e as cotas no PostgreSQL. Com `DB_MAX_CONNECTIONS=10`, três réplicas permitem até 30 conexões da aplicação. Reserve capacidade adicional para migrações e outros serviços.

O escalonamento é manual. Não há controlador por CPU, limite de CPU por réplica ou proteção contra queda do host. Antes de ampliar, verifique CPU, latência, conexões e contenção no banco.

### Desenvolvimento

Leia [as regras](AGENTS.md) e a [skill local](.agents/skills/shorturl-development/SKILL.md). Escreva BDD em português antes de alterar comportamento, atualize os cenários a cada feature e use uma branch feat/ ou fix/ por demanda. Reproduza bugs com teste falhando antes de corrigi-los.

Os cenários de API e implantação usam Godog. Os cenários de GUI usam playwright-bdd. Rode `make test-e2e` para Chromium e Pixel 7. Para salvar capturas das telas em 320, 390, 768, 1280 e 1920 px, use `CAPTURAS="$PWD/reports/telas" make test-e2e`. Para os seis perfis execute `cd web && npx playwright install && cd ..` e `FULL_BROWSER=1 make test-e2e`. Testes executam em banco descartável. Os relatórios em web/test-results, web/playwright-report, web/coverage e reports são locais e podem conter chaves sintéticas.

`make quality` verifica a compilação TypeScript, go vet, testes, condições de corrida, cobertura da lógica em internal/app e App.tsx, BDD, GUI e carga rápida. [Perfis do Vegeta](docs/load.md) incluem o ensaio de 500 requisições/minuto por 15 minutos via `make test-load PROFILE=load`. A medição local é direta no servidor HTTP Go e não inclui Caddy ou TLS.

<a id="english"></a>

Os testes de implantação (`make test-bdd`) também exigem `ansible-playbook` e `curl`.

## English

12e.link packages a Go backend and a React and Tailwind frontend in one container. PostgreSQL stores links and click counts. Select **EN** to switch to English or **PT** to return to Portuguese. The browser remembers your choice.

Sign in to create links of up to two years. In **My links**, the table becomes a list on narrow screens. Open a row to manage or disable a link. Disabled links stay in the table. To permanently delete one link or several on the same page, select them and confirm after seven seconds or cancel. Deletion clears the destination and owner. The code stays reserved and returns 410.

Dates follow the site language and use your device’s time zone. For **Custom** validity, type `mm/dd/yyyy hh:mm` in English or `dd/mm/aaaa hh:mm` in Portuguese, using a 24-hour clock. You can also open the calendar button and use touch or the keyboard. Switching languages preserves the expiration time.

### Public pages and abuse reports

The footer links to `/privacy` (privacy and cookies), `/terms` and `/abuse`. All three pages are available without signing in, in Portuguese and English. Before publication, fill in `controlador` in `web/src/Legal.tsx` and have counsel review the text, including the proposed minimum age of 18.

Send personal data requests to privacidade@trimroster.com. Email the short link and reason to abuse@trimroster.com without opening the destination. The link opens your email client. After checking the domain, code and evidence, operators can use `docker compose exec shorturl /app/shorturl revoke CODE` for a single link or `docker compose exec shorturl /app/shorturl block CODE` to block the owner, end all sessions and disable all their links. Only use `revoke` for ownerless links.

### Run locally

With Docker, Compose and Make installed, run `make dev` and open [localhost:8080](http://localhost:8080). The `shorturl-dev_pgdata` Docker volume keeps local data across restarts and container replacements. The development stack uses its own network.

For a host build, install Go 1.26, Node 22.13+, npm, Python 3 and Vegeta (`go install github.com/tsenart/vegeta/v12@v12.13.0`). Run `make install` followed by `make quality`. Testcontainers requires Docker access. Run `make build` to compile the frontend first and embed it in `reports/shorturl`.

Creating a link requires sign in, so local use needs a configured OpenID Connect provider (see Sign in). Automated tests use a fake provider.

### HTTP API

The default and maximum lifetime is two years. Expiration stops redirects and retains the record. Send `Accept-Language: en` or `pt-BR` for localized error messages. Unsupported or missing preferences default to Portuguese. The error response identifies its language with `Content-Language`. JSON field names remain unchanged.

| Method and path | Behavior |
|---|---|
| POST /api/v1/urls | Accepts url and optional RFC 3339 expires_at. Returns 201 with short_url and link details. |
| GET /api/v1/urls?page=N | Lists the account's links, 20 per page, newest first. Returns links and has_more. |
| GET /{code} | Counts a redirect and returns a non-cacheable 302. Includes bots and repeat visits. |
| HEAD /{code} | Checks the destination without counting a visit. |
| DELETE /api/v1/urls | Requires a session and matching Origin. Send `{"codes":["AbCd1234"]}` with 1 to 20 valid codes. Deletes only owned links and returns 204 even without matches. Invalid batches return 400. |
| GET /api/v1/urls/{code} | Returns private details including click_count, created_at, expires_at, last_accessed_at and status. |
| DELETE /api/v1/urls/{code} | Permanently disables the link and returns 204. Safe to repeat. |
| GET /health/live, /health/ready, /metrics | Available on internal port 9090. |

Creation, listing and management use the sign in session cookie. Without a session the response is 401; a code owned by another account returns 404, like an unknown code; a request from another origin returns 403. Error codes include 400 for invalid input, 404 for unknown codes, 410 for inactive links, 429 for rate limits and 503 for unavailability. Creation never fetches the destination. Internationalized domains are accepted and redirects use the equivalent ASCII form. Ports outside 1 to 65535 are rejected. Checks on literal addresses do not inspect DNS results or site reputation.

### Sign in

Sign in uses OpenID Connect with PKCE. Social providers are configured in the identity provider, not in ShortURL. Set `OIDC_ISSUER` and `OIDC_CLIENT_ID`; `OIDC_CLIENT_SECRET` is only needed for confidential clients and `OIDC_ORG_ID` restricts sign in to one Zitadel organization. Register `PUBLIC_BASE_URL/auth/callback` as the redirect URI and `PUBLIC_BASE_URL/` as the post logout URI. Creating and managing links requires sign in, with per network and per account quotas; redirects stay public. Without `OIDC_ISSUER` nobody can create links, including locally. To block an abuser run `docker compose exec shorturl /app/shorturl block CODE`: the account owning the link loses its sessions and all links. Links created before this version have no account and use `revoke`. Sessions last 7 days and the database stores only a hash of their identifier.

To brand the Zitadel sign in screen, use the [Ansible playbook](deploy/ansible/README.md).

### Operations

See the [deployment guide](docs/deployment.md) for Caddy, PostgreSQL, Prometheus and Grafana. Only authorized operators should run `docker compose exec shorturl /app/shorturl revoke CODE`. Records are retained and codes are never reused. Changing PUBLIC_BASE_URL does not keep the previous domain online.

Per-address rate limits use one-minute windows in shared PostgreSQL. Each IPv4 address has its own quota, while IPv6 addresses in the same /64 share one. Paths that cannot be a code, such as /favicon.ico, return 404 without using the quota. The trusted proxy is resolved at startup. Recreate the replicas when Caddy’s IP changes. Only trusted containers should join the Docker network because members can reach the metrics port.

### Horizontal scaling

Once the production stack is configured, run `docker compose up -d --scale shorturl=3 shorturl` to request three replicas on the same host. Check them with `docker compose ps shorturl`. Use `--scale shorturl=1` to return to one replica. The development stack binds a fixed port and supports one replica.

The sample Caddy configuration refreshes Docker DNS every 10 seconds and distributes requests in round-robin order. Prometheus refreshes targets every 15 seconds. Replicas share click counts, revocations and rate limits through PostgreSQL. At the default `DB_MAX_CONNECTIONS=10`, three replicas can open up to 30 application connections. Allow extra capacity for migrations and other clients.

Scaling is manual. The stack has no CPU autoscaler, per-replica CPU quota or host failover. Check CPU, latency, database connections and contention before scaling out.

### Development

Read the [project rules](AGENTS.md) and [local skill](.agents/skills/shorturl-development/SKILL.md). Write Gherkin scenarios in Portuguese before implementation. Update affected scenarios for each feature. Use one feat/ or fix/ branch per change. Reproduce bugs with a failing regression test before fixing them.

API and deployment scenarios use Godog. Browser scenarios use playwright-bdd. Run `make test-e2e` for Chromium and Pixel 7. To capture screens at 320, 390, 768, 1280 and 1920 px, run `CAPTURAS="$PWD/reports/telas" make test-e2e`. For all six profiles, run `(cd web && npx playwright install)` followed by `FULL_BROWSER=1 make test-e2e`. Tests use a disposable database. Reports under web/test-results, web/playwright-report, web/coverage and reports may contain synthetic keys. Keep them private.

`make quality` checks TypeScript compilation, go vet, tests, races, coverage of internal/app and App.tsx, BDD, browser flows and a quick load test. The [Vegeta profiles](docs/load.md) include a 15-minute run at 500 requests per minute with `make test-load PROFILE=load`. These tests target Go directly and exclude Caddy and TLS.

[Voltar ao português](#portugues)

Deployment tests (`make test-bdd`) also require `ansible-playbook` and `curl`.
