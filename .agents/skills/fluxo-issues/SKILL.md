---
name: fluxo-issues
description: Use antes de criar ou editar issues no GitHub do ShortURL, antes de commitar e antes de abrir PR. Define tipo, etiquetas, mensagem de commit e o registro no HISTORICO.md.
---

# Issues, commits e histórico

## Issues

Toda issue recebe um **tipo** e ao menos uma **etiqueta de área**.

| Tipo | Quando usar | id (GraphQL) |
|---|---|---|
| `Bug` | Algo que deveria funcionar e não funciona, inclusive falha de segurança | `IT_kwDOAcE5O84GzLAf` |
| `Feature` | Funcionalidade nova ou mudança de comportamento | `IT_kwDOAcE5O84GzLAg` |
| `Task` | Estudo, planejamento, infraestrutura, documentação, manutenção | `IT_kwDOAcE5O84GzLAe` |

Etiquetas de área: `segurança`, `autenticação`, `privacidade`, `links`,
`interface`, `infra`, `ci-cd`, `documentação`. Não use `bug` nem
`enhancement`, que repetem o tipo.

O repositório é público: não escreva em issues, commits ou PRs endereços de
servidor, detalhes da infraestrutura privada, e-mails ou segredos.

```bash
id=$(gh api repos/judsonra/shorturl/issues/N -q .node_id)
gh api graphql -f query="mutation{updateIssue(input:{id:\"$id\",issueTypeId:\"IT_...\"}){issue{number}}}"
echo '{"labels":["autenticação"]}' | gh api -X POST repos/judsonra/shorturl/issues/N/labels --input -
```

## Commits e PRs

- Uma demanda, uma branch (`feat/` ou `fix/`, ver `fluxo-branches`), um
  commit. Em funcionalidade nova, o commit `docs(bdd)` dos cenários vem antes.
- Título `tipo(escopo): descrição curta`, em português. O corpo explica o
  porquê e termina com um parágrafo "Testado:".
- Registre a mudança em `HISTORICO.md` no mesmo commit.
- Envie a branch e pare. Quem abre a decisão de mesclar é o responsável pelo
  repositório.
