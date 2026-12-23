# Marca da tela de login

## Português

O `login-marca.yml` aplica a identidade visual do ShortURL na tela de login de
uma organização do Zitadel: cores, logo, ícone e os textos em português e
inglês. Usa só recursos nativos (política de marca e textos do login), sem
alterar a tela. Ele lê o que existe e grava apenas o que estiver diferente.

Requisitos: ansible-core 2.15 ou mais novo, `curl` no host de destino e um token
de conta de serviço que possa gerenciar a organização.

```bash
export ZITADEL_URL=https://auth.example.org
read -rs ZITADEL_TOKEN && export ZITADEL_TOKEN

ansible-playbook deploy/ansible/login-marca.yml --check   # só informa as pendências
ansible-playbook deploy/ansible/login-marca.yml           # aplica
```

| Variável | Uso |
|---|---|
| `zitadel_url` | Endereço do Zitadel (ou `ZITADEL_URL`) |
| `zitadel_org_name` | Organização, `12e.link` por padrão |
| `zitadel_org_id` | Identificador da organização, para tokens que não podem pesquisar pelo nome |
| `zitadel_token_file` | Lê o token de um arquivo no host de destino, em vez de `ZITADEL_TOKEN` |

Para rodar no próprio servidor, sem copiar o token de lá:

```bash
ansible-playbook -i 'usuario@servidor,' -e alvo=all -b \
  -e zitadel_token_file=/caminho/do/token deploy/ansible/login-marca.yml
```

O nome da organização precisa ser o mesmo que o ShortURL usa (`OIDC_ORG_ID`).
A tela de login guarda a marca em cache, então a mudança pode levar até uma hora
para aparecer. Para mudar cores ou textos, edite `vars/marca.yml`; para o logo,
troque os arquivos de `files/`.

O playbook não cria a organização, o aplicativo OpenID Connect nem os
provedores sociais.

## English

`login-marca.yml` applies the ShortURL visual identity (colors, logo, icon and
Portuguese and English texts) to the sign in screen of a Zitadel organization,
using native branding and translation settings only. It writes only what differs.

Requirements: ansible-core 2.15+, `curl` on the target host and a service
account token that can manage the organization. Set `ZITADEL_URL` and
`ZITADEL_TOKEN` (or `zitadel_token_file`), then run it with `--check` to see
pending changes and without it to apply. `zitadel_org_name` defaults to
`12e.link`; `zitadel_org_id` skips the search by name. The sign in screen caches
branding for up to one hour. The playbook does not create the organization, the
application or the social providers.
