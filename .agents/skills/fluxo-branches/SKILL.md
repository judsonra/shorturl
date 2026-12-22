---
name: fluxo-branches
description: Use antes de iniciar qualquer nova função ou correção no ShortURL, para criar a branch feat/nome-funcao ou fix/nome-correcao, escrever o BDD em Gherkin antes de implementar e seguir a ordem obrigatória de testes.
---

# Uma branch e um teste por demanda

## 1. Criar a branch antes de editar

| Demanda | Branch | Exemplo |
|---|---|---|
| Nova função | `feat/nome-funcao` | `feat/qr-code` |
| Correção | `fix/nome-correcao` | `fix/cota-ipv6` |

- Use uma branch para cada função ou correção. Se surgir outra demanda no caminho, registre-a e trate-a em outra branch.
- O nome deve seguir `^(feat|fix)/[a-z0-9]+(-[a-z0-9]+)*$`: minúsculas, sem acentos, palavras separadas por hífen.
- Confira `git status` e preserve o trabalho local. Parta da main atualizada ou da ponta de uma dependência ainda em revisão.
- Crie com `git switch -c feat/nome-funcao` ou `git switch -c fix/nome-correcao`. Nunca desenvolva direto na main.
- Não publique, integre nem exclua branches sem autorização.

## 2. Nova função: BDD em Gherkin antes de implementar

Não escreva código da função antes de o BDD existir. A ordem é obrigatória:

1. Revise os `.feature` impactados e escreva o BDD em Gherkin, em português, na pasta correspondente: `features/api`, `features/gui` ou `features/deploy`.
2. Identifique o requisito com `@FT-...`, usando o próximo número livre, e cubra sucesso, erros e limites.
3. Automatize cada cenário com Godog (API e deploy) ou playwright-bdd (GUI).
4. Execute e confirme que os cenários falham pela ausência da função, não por erro de compilação ou ambiente.
5. Só então implemente, até os cenários passarem.
6. Refatore e rode a regressão. Nenhuma função é concluída sem BDD automatizado.

Modelo:

```gherkin
# language: pt
Funcionalidade: Nome da funcionalidade
  Como <quem usa>
  Quero <ação>
  Para <benefício>

  @FT-000
  Cenário: Caminho de sucesso
    Dado <contexto inicial>
    Quando <ação>
    Então <resultado observável>

  @FT-000
  Esquema do Cenário: Erros e limites
    Dado <contexto inicial>
    Quando informo "<entrada>"
    Então recebo <resultado>

    Exemplos:
      | entrada | resultado |
      | ...     | ...       |
```

Descreva o comportamento percebido por quem usa, sem detalhes de implementação. Cada cenário verifica um único comportamento. Substitua `@FT-000` e os trechos entre `<` e `>` fixos do modelo; em `Esquema do Cenário`, mantenha `<coluna>` para os valores de `Exemplos`.

## 3. Correção: testar, simular o erro e só então corrigir

1. Escreva o cenário `@regressao @BUG-...` e o teste que reproduz o problema.
2. Simule o erro executando o teste no código original. Registre o comando, o resultado esperado e a falha obtida.
3. Confirme que a falha é o próprio bug. Erro de compilação, ambiente ou infraestrutura não serve como prova. Se não reproduzir, continue investigando e não altere o código.
4. Só depois desenvolva a correção.
5. Execute o mesmo teste, sem enfraquecê-lo, e confirme que passa. Mantenha-o na suíte e rode a regressão.

## 4. Concluir

Atualize a documentação na mesma branch, rode `make quality` e informe evidências, cobertura e lacunas. As demais regras estão na skill `shorturl-development`.
