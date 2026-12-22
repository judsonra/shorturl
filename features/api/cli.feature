# language: pt
Funcionalidade: Operar a aplicação pela linha de comando

  @FT-014
  Cenário: Executar revoke com o código de um link ativo
    Dado crio um link válido
    Quando executo revoke para esse código
    Então o acesso retorna 410

  @FT-024
  Esquema do Cenário: Diagnosticar erros de inicialização
    Quando executo a CLI com <erro>
    Então o processo termina com código 1 e informa "<mensagem>"

    Exemplos:
      | erro                     | mensagem                  |
      | comando desconhecido     | Use serve, migrate, revoke CODIGO, block CODIGO ou healthcheck |
      | DATABASE_URL ausente     | DATABASE_URL ausente      |
      | PUBLIC_BASE_URL inválida | PUBLIC_BASE_URL inválida  |
