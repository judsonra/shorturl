# Testes de caracterização

Rode `go test -count=1 ./internal/app ./tests/deploy` para executar o Godog em modo estrito. A suíte [da CLI](../features/api/cli.feature) fica em API para reutilizar o PostgreSQL descartável de `TestFlows`. O teste compila o binário em diretório temporário e fornece um HTML mínimo por meio de `go build -overlay`. O processo recebe apenas as variáveis necessárias ao caso. O [Compose](../features/deploy/network.feature) é validado com `docker compose config` e as variáveis de exemplo.

Rode `make test-e2e` para compilar o site e executar os [cenários do navegador](../features/gui/uso.feature) em Chromium e Pixel 7. O servidor local da suíte GUI confia no loopback para separar as cotas por cenário. Os acessos ao link curto param no 302. Os novos testes simulam a falha de conexão, a resposta de cota e o vencimento na gestão. O [contrato HTTP](../features/api/contrato.feature) e os [cenários de operação](../features/api/operacao.feature) exercitam as rotas Go com banco descartável, incluindo cotas e expiração reais.

| Requisito | Comportamento |
|---|---|
| @FT-020 | Cabeçalhos de segurança do site |
| @FT-021 | Contadores de operações e falhas em /metrics |
| @FT-022 | Entrega da página inicial, gestão, recursos e resposta a rota desconhecida |
| @FT-023 | Restrições de privilégios das réplicas |
| @FT-024 | Diagnóstico de comandos e configuração inválidos pela CLI |
| @FT-025 | Orientação após falha de conexão na criação |
