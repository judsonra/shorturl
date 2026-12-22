# Carga de redirecionamentos

```gherkin
# language: pt
@FT-003 @FT-006 @carga
Funcionalidade: Redirecionar sob carga
  Cenário: Acessar repetidamente o mesmo código
    Dado que o servidor local criou um link válido em banco isolado
    Quando o Vegeta solicita o link sem seguir o destino
    Então a resposta esperada é HTTP 302
    E até 500 requisições por minuto o p95 fica abaixo de 200 ms
    E o p99 fica abaixo de 500 ms
    E menos de 0,1% das respostas são inesperadas
```

Instale Vegeta com `go install github.com/tsenart/vegeta/v12@v12.13.0`. É preciso ter Python 3 e Docker para executar a suíte Go que prepara o banco e o servidor descartáveis. Na raiz, execute:

```sh
SUITE=load PROFILE=quick go test -count=1 -run '^TestFlows$' -timeout 3h ./internal/app
```

| PROFILE | Pedidos por minuto | Duração |
|---|---:|---:|
| quick | 300 | 2 s |
| smoke (padrão) | 10 | 1 min |
| nominal | 50 | 15 min |
| moderate | 250 | 15 min |
| load | 500 | 15 min |
| spike | 1500 | 5 min |
| stress | 3000 | 5 min |
| soak | 50 | 2 h |

Use quick para validar a instalação. Cada rodada salva resultados brutos, JSON, texto e gráfico HTML em uma nova pasta de `reports/load`. O cálculo de erros considera todos os códigos diferentes de 302, inclusive falhas de transporte. Spike e stress são diagnósticos e exigem ao menos um 302. A prova de consistência do contador entre réplicas ocorre separadamente na suíte Godog. Os resultados locais medem o serviço Go sem a latência do proxy ou do site de destino.

## English

### Redirect load tests

Install Vegeta with `go install github.com/tsenart/vegeta/v12@v12.13.0`. The Go test harness needs Python 3 and Docker. Run `make test-load PROFILE=quick` at the repository root to verify the installation. The harness creates a disposable database, HTTP server and valid short link. Vegeta repeatedly requests the same code without following the destination.

| Profile | Requests per minute | Duration |
|---|---:|---:|
| quick | 300 | 2 s |
| smoke (default) | 10 | 1 min |
| nominal | 50 | 15 min |
| moderate | 250 | 15 min |
| load | 500 | 15 min |
| spike | 1500 | 5 min |
| stress | 3000 | 5 min |
| soak | 50 | 2 h |

Up to 500 requests per minute, p95 must stay below 200 ms, p99 below 500 ms and unexpected responses below 0.1%. Every outcome other than HTTP 302 counts as unexpected, including transport errors. Spike and stress are diagnostic and require at least one 302. Each run writes raw results, JSON, text and an HTML chart to its own directory in reports/load. Godog separately verifies counter consistency across replicas. Local measurements exclude the reverse proxy and destination website.
