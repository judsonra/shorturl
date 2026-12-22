# language: pt
@FT-039
Funcionalidade: Excluir minha conta do encurtador
  Cenário: Excluir todos os links e sessões da conta
    Dado que criei 21 links e outra conta criou 1
    E tenho uma segunda sessão e um link já invalidado
    Quando solicito a exclusão da minha conta
    Então a exclusão retorna 204
    E todos os meus códigos ficam reservados sem destino e retornam 410
    E nenhuma das minhas sessões continua válida
    E o link da outra conta continua ativo

  Cenário: Excluir uma conta sem links
    Quando solicito a exclusão da minha conta
    Então a exclusão retorna 204
    E nenhuma das minhas sessões continua válida

  Esquema do Cenário: Recusar exclusão indevida
    Dado que criei 1 links e outra conta criou 0
    Quando solicito a exclusão <condição>
    Então a exclusão retorna <status>
    E os dados e o bloqueio original são preservados

    Exemplos:
      | condição           | status |
      | sem sessão         | 401    |
      | sem origem         | 403    |
      | de outra origem    | 403    |
      | com conta bloqueada | 401   |
