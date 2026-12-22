# language: pt
Funcionalidade: Ciclo do link
  @FT-001 @FT-003 @FT-006 @FT-015
  Cenário: Redirecionar com consistência
    Dado crio um link válido
    Quando faço 1000 acessos simultâneos entre duas réplicas
    Então o contador mostra 1000

  @FT-005
  Cenário: Invalidar definitivamente
    Dado crio um link válido
    Quando invalido o link
    Então o acesso retorna 410
    E o contador mostra 0

  @FT-004
  Cenário: Expiração
    Dado crio um link válido
    Quando a validade termina
    Então o acesso retorna 410

  @FT-007 @FT-008
  Cenário: Gestão pela conta
    Dado crio um link válido
    Então outra conta não consegue gerenciar o link

  @FT-009
  Cenário: Limitar abuso
    Dado crio um link válido
    Então a cota compartilhada bloqueia nova criação

  @FT-009 @BUG-004 @regressao
  Esquema do Cenário: Aplicar a cota à rede do cliente
    Quando "<primeiro>" esgota a cota de criação
    Então a criação a partir de "<segundo>" retorna <status>

    Exemplos: mesma rede IPv6 /64
      | primeiro            | segundo                              | status |
      | 2001:db8:0:1::1     | 2001:db8:0:1::2                      | 429    |
      | 2001:db8:0:2::1     | 2001:db8:0:2:ffff:ffff:ffff:ffff     | 429    |

    Exemplos: redes IPv6 distintas
      | primeiro            | segundo                              | status |
      | 2001:db8:0:3::1     | 2001:db8:0:4::1                      | 201    |

    Exemplos: IPv4 continua individual
      | primeiro            | segundo                              | status |
      | 192.0.2.10          | 192.0.2.11                           | 201    |
      | 192.0.2.20          | ::ffff:192.0.2.20                    | 429    |
      | ::ffff:192.0.2.30   | ::ffff:192.0.2.31                    | 201    |

  @FT-009 @BUG-005 @regressao
  Esquema do Cenário: Caminhos que não são códigos preservam a cota de acessos
    Dado crio um link válido
    Quando um visitante com cota de 1 acesso pede "<caminho>" 3 vezes
    Então todos os pedidos recebem 404
    E o visitante ainda consegue abrir o link

    Exemplos:
      | caminho      |
      | /favicon.ico |
      | /robots.txt  |
      | /abcdefg     |
      | /abcdefghi   |

  @FT-009 @BUG-005 @regressao
  Cenário: Códigos bem formados e inexistentes continuam sujeitos à cota
    Quando um visitante com cota de 1 acesso pede "/zzzzzzzz" 2 vezes
    Então o último pedido recebe 429

  @FT-002
  Esquema do Cenário: Validar destino e prazo
    Então a criação com <dados> retorna 400
    Exemplos:
      | dados |
      | {"url":"file:///tmp"} |
      | {"url":"https://example.org","expires_at":"2099-01-01T00:00:00Z"} |
      | {"url":"https://example.org","expires_at":"2001-01-01T00:00:00Z"} |

  @FT-014
  Cenário: Invalidação pelo operador
    Dado crio um link válido
    Quando o operador invalida o código
    Então o acesso retorna 410

  @FT-016
  Cenário: Falha na conexão
    Dado crio um link válido
    Quando uma réplica perde o acesso ao banco
    Então essa réplica sinaliza indisponibilidade

  @FT-016 @BUG-006 @regressao
  Esquema do Cenário: Desistência do visitante não é falha de banco
    Dado crio um link válido
    Quando o visitante desiste <momento>
    Então a desistência é medida sem contar como falha de banco nem erro 5xx

    Exemplos:
      | momento                      |
      | antes da consulta            |
      | enquanto o banco processa    |

  @FT-016 @BUG-006 @regressao
  Cenário: Falha real do banco continua gerando alerta
    Dado crio um link válido
    Quando uma réplica perde o acesso ao banco
    Então a falha de banco é contada com erro 503

  @FT-004 @FT-006
  Cenário: Consultar o destino sem contar visita
    Dado crio um link válido
    Quando consulto apenas os cabeçalhos
    Então o contador mostra 0

  @FT-019
  Esquema do Cenário: Responder no idioma solicitado sem alterar o status HTTP
    Quando consulto um código inválido com idioma "<preferencia>"
    Então recebo 404 em "<idioma>" com a mensagem "<mensagem>"

    Exemplos:
      | preferencia          | idioma | mensagem             |
      | en-US                | en     | Link not found.      |
      | pt-BR                | pt-BR  | Link não encontrado. |
      | pt;q=0.3,en;q=0.9    | en     | Link not found.      |
      | fr                   | pt-BR  | Link não encontrado. |
      | en;q=0               | pt-BR  | Link não encontrado. |
