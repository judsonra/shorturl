# language: pt
Funcionalidade: Contrato público e gestão privada

  @FT-001 @FT-004 @FT-007
  Cenário: Criar sem informar prazo
    Quando encurto um destino público
    Então recebo os dados do link ativo sem acessos, válido por dois anos
    E a chave só aparece no fragmento do endereço de gestão da criação

  @FT-004
  Cenário: Personalizar até o limite de dois anos
    Quando solicito vencimento daqui a dois anos
    Então a criação preserva o instante solicitado

  @FT-002
  Esquema do Cenário: Recusar destinos restritos e JSON incompleto
    Então a criação com <dados> retorna 400

    Exemplos:
      | dados                                   |
      | {"url":"https://user:pass@example.org"} |
      | {"url":"http://localhost"}              |
      | {"url":"http://api.localhost"}          |
      | {"url":"http://10.1.2.3"}               |
      | {"url":"http://192.0.2.4"}              |
      | {"url":"http://127.0.0.1"}              |
      | {"url":"https://[fd00::1]"}             |
      | {"url":"https://[2001:db8::1]"}         |
      | {"url":"https://[::1]"}                 |
      | {"url":"https://SHORT.test/a"}          |
      | {"url":"https://example.org"            |

  @FT-002
  Esquema do Cenário: Respeitar o tamanho máximo
    Quando envio uma criação com <campo> de <bytes> bytes
    Então a resposta HTTP é <status>

    Exemplos:
      | campo | bytes | status |
      | URL   | 4096  | 201    |
      | URL   | 4097  | 400    |
      | corpo | 16384 | 201    |
      | corpo | 16385 | 400    |

  @FT-002 @FT-003
  Esquema do Cenário: Redirecionar sem perder o destino
    Dado um link para "<destino>"
    Quando visito o endereço curto
    Então recebo 302 com Location igual ao destino e Cache-Control no-store

    Exemplos:
      | destino                                  |
      | https://8.8.8.8/a?x=1&y=a%20b#fim        |
      | http://[2606:4700:4700::1111]/dns        |
      | https://example.org/doc?q=a%2Fb#parte    |

  @FT-002 @FT-003 @BUG-007 @regressao
  Esquema do Cenário: Encaminhar para endereços com acentos
    Dado um link para "<destino>"
    Quando visito o endereço curto
    Então sou encaminhado para "<endereço>"

    Exemplos: domínios internacionais
      | destino                         | endereço                              |
      | https://ação.com.br/x           | https://xn--ao-siap.com.br/x           |
      | https://AÇÃO.com.br:8443/x?a=1  | https://xn--ao-siap.com.br:8443/x?a=1  |
      | https://пример.рф               | https://xn--e1afmkfd.xn--p1ai         |
      | https://xn--e1afmkfd.xn--p1ai/  | https://xn--e1afmkfd.xn--p1ai/        |

    Exemplos: caminho, consulta e fragmento
      | destino                         | endereço                              |
      | https://example.org/ação%2Fb    | https://example.org/a%C3%A7%C3%A3o%2Fb |
      | https://example.org/?q=é#fé     | https://example.org/?q=%C3%A9#f%C3%A9  |

  @FT-002 @BUG-007 @regressao
  Esquema do Cenário: Recusar domínios malformados ou disfarçados
    Então a criação com <dados> retorna 400

    Exemplos: hífen na borda e tamanho
      | dados                                   |
      | {"url":"https://-example.org"}          |
      | {"url":"https://example-.org"}          |
      | {"url":"https://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.org"} |

    Exemplos: destinos restritos escritos com outros caracteres
      | dados                                   |
      | {"url":"http://１２７.0.0.1"}             |
      | {"url":"http://127。0。0。1"}             |
      | {"url":"http://api.ｌｏｃａｌｈｏｓｔ"}   |
      | {"url":"https://ＳＨＯＲＴ.test/a"}      |

  @FT-002 @BUG-007 @regressao
  Esquema do Cenário: Conferir os limites do domínio e da porta
    Então a criação com <dados> retorna <status>

    Exemplos:
      | dados                                   | status |
      | {"url":"https://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.org"} | 201 |
      | {"url":"https://r3---sn-a.example.org"} | 201    |
      | {"url":"https://example.org:1"}         | 201    |
      | {"url":"https://example.org:65535"}     | 201    |
      | {"url":"https://example.org:0"}         | 400    |
      | {"url":"https://example.org:65536"}     | 400    |
      | {"url":"https://8.8.8.8:99999"}         | 400    |

  @FT-003
  Esquema do Cenário: Código ausente ou fora do formato
    Quando solicito a página "<rota>"
    Então a resposta HTTP é 404

    Exemplos:
      | rota      |
      | /Abcd1234 |
      | /Abcd123  |
      | /Abcd123! |

  @FT-006 @FT-007
  Cenário: Consultar a última visita
    Dado encurto um destino público
    Quando visito o endereço curto
    Então a gestão mostra os dados originais, um acesso e o instante da visita

  @FT-004 @FT-007
  Cenário: Preservar a gestão após o vencimento
    Dado crio um link válido
    Quando a validade termina
    Então a gestão indica "expired"

  @FT-005
  Cenário: Repetir a invalidação
    Dado encurto um destino público
    Quando solicito duas invalidações
    Então ambas retornam 204 e a gestão indica "revoked"

  @FT-008
  Esquema do Cenário: Negar consulta e invalidação sem autorização
    Dado encurto um destino público
    Quando tento gerenciar com <condição>
    Então consulta e invalidação retornam 403

    Exemplos:
      | condição           |
      | chave ausente      |
      | código inexistente |
