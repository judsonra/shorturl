# ShortURL
Use a skill .agents/skills/shorturl-development/SKILL.md.
Para issues, commits e PRs, siga .agents/skills/fluxo-issues/SKILL.md.
Antes de iniciar uma nova função ou correção, siga também .agents/skills/fluxo-branches/SKILL.md. Toda função exige BDD em Gherkin escrito antes da implementação e automatizado como teste. Toda correção exige teste e simulação do erro antes do desenvolvimento.
Leia as instruções locais e superiores. Confira git status e branch. Preserve o trabalho local. Parta da main atualizada ou da ponta de uma dependência ainda em revisão. Antes de editar, crie uma branch nova por demanda conforme ^(feat|fix)/[a-z0-9]+(-[a-z0-9]+)*$. Use feat/ para funcionalidade e fix/ para bug. Nunca desenvolva direto na main. Não publique, integre nem exclua branches sem autorização.

Em toda feature, revise os .feature impactados e atualize o Gherkin em português antes do código. Identifique requisitos com @FT-... e cubra sucesso, erros e limites. Automatize cada cenário com Godog ou playwright-bdd. Crie testes que falhem pelo comportamento ausente, implemente, refatore e rode a regressão. Toda mudança visual exige Playwright. Caminhos críticos exigem Vegeta em ambiente isolado.

Para cada bug crie primeiro o cenário @regressao @BUG-... e um teste reproduzível. Rode no código original e registre comando, resultado esperado e falha real. Falhas de infraestrutura não comprovam o bug. Se não reproduzir, continue investigando antes de corrigir. Depois da reprodução, corrija, execute o mesmo teste, mantenha-o e rode a regressão. Nunca enfraqueça testes para obter aprovação.

Atualize documentação na mesma branch. Rode make quality e informe evidências, cobertura e lacunas. Não use produção em testes.

## English

Use the project skill at `.agents/skills/shorturl-development/SKILL.md`.

Before starting a feature or fix, also follow `.agents/skills/fluxo-branches/SKILL.md`. Every feature needs a Gherkin BDD scenario written before implementation and automated as a test. Every fix needs a test that reproduces the failure before the code changes.

Read local and parent instructions, check Git status and the current branch, and preserve existing work. Start from the current main branch or the tip of a dependency under review. Before editing, create a new branch per request matching `^(feat|fix)/[a-z0-9]+(-[a-z0-9]+)*$`. Use feat/ for features and fix/ for bugs. Never develop directly on main. Do not publish, merge or delete branches without authorization.

Review affected features and update Portuguese Gherkin first. Use @FT identifiers for requirements and cover success, errors and boundaries. Automate every scenario with Godog or playwright-bdd. Write a failing test before implementation, refactor and run regression tests. Visual changes require Playwright. Critical paths require Vegeta in isolation.

For every bug add an @regressao @BUG scenario and a reproducible test before fixing it. Record the original command, expected result and actual failure. Infrastructure failures do not demonstrate the bug. Investigate until reproduced, then fix it and rerun the same test. Retain it and run the regression suite. Never weaken a test to make it pass.

Update documentation on the same branch. Run make quality and report evidence, coverage and gaps. Never use production for testing.
