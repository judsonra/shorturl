# language: pt
Funcionalidade: Operação HTTP

  @FT-009
  Esquema do Cenário: Limitar cada rota de forma independente
    Dado uma cota de uma requisição por rota
    Quando consumo a cota de <rota>
    Então a repetição retorna 429 e as demais rotas continuam disponíveis

    Exemplos:
      | rota              |
      | criação           |
      | gestão            |
      | redirecionamento  |

  @FT-009
  Esquema do Cenário: Identificar a origem da cota
    Dado uma cota de uma requisição por rota
    Quando mudo apenas o último IP de X-Forwarded-For via origem <origem>
    Então a resposta HTTP é <status>

    Exemplos:
      | origem         | status |
      | confiável      | 201    |
      | não confiável  | 429    |

  @FT-019
  Esquema do Cenário: Explicar falhas no idioma solicitado
    Quando solicito em "<idioma>" uma operação com <falha>
    Então recebo <status> em "<idioma>" com o texto "<mensagem>"

    Exemplos:
      | idioma | falha             | status | mensagem                                  |
      | pt-BR  | destino inválido  | 400    | URL ou validade inválida.                 |
      | en     | destino inválido  | 400    | Invalid URL or expiration date.           |
      | pt-BR  | link de outra conta | 404  | Link não encontrado.                      |
      | en     | link de outra conta | 404  | Link not found.                           |
      | pt-BR  | link invalidado   | 410    | Link expirado ou invalidado.              |
      | en     | link invalidado   | 410    | Link expired or disabled.                 |
      | pt-BR  | cota esgotada     | 429    | Limite atingido. Tente no próximo minuto. |
      | en     | cota esgotada     | 429    | Rate limit reached. Try again in a minute.|
      | pt-BR  | banco inacessível | 503    | Serviço indisponível.                     |
      | en     | banco inacessível | 503    | Service unavailable.                      |

  @FT-020
  Cenário: Proteger a navegação
    Quando solicito a página "/"
    Então os cabeçalhos restringem referenciador, detecção de tipo e conteúdo

  @FT-016
  Esquema do Cenário: Consultar a saúde da réplica com banco disponível
    Quando consulto o monitor em "<rota>"
    Então a resposta HTTP é 200

    Exemplos:
      | rota          |
      | /health/live  |
      | /health/ready |

  @FT-021
  Cenário: Medir o ciclo do link
    Dado encurto um destino público
    E visito o endereço curto
    Quando invalido esse endereço e consulto /metrics
    Então os contadores registram uma criação, um redirecionamento e uma invalidação

  @FT-022
  Esquema do Cenário: Servir páginas e recursos do site
    Quando solicito a página "<rota>"
    Então o site responde <status> com "<conteúdo>"

    Exemplos:
      | rota             | status | conteúdo             |
      | /                | 200    | aplicação            |
      | /manage/abcd1234 | 200    | aplicação            |
      | /links           | 200    | aplicação            |
      | /assets/main.js  | 200    | script               |
      | /outra/pagina    | 404    | Link não encontrado. |

  @FT-021
  Esquema do Cenário: Contabilizar operações recusadas
    Quando solicito em "pt-BR" uma operação com <falha>
    Então a resposta HTTP é <status>
    E /metrics registra uma ocorrência em "<contador>"

    Exemplos:
      | falha             | status | contador                                 |
      | cota esgotada     | 429    | shorturl_rate_limit_rejected_total        |
      | banco inacessível | 503    | shorturl_db_errors_total                  |
      | link vencido      | 410    | shorturl_expired_access_total             |
