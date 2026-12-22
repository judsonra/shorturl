# language: pt
Funcionalidade: Área privada com os meus links
  Como pessoa que entrou
  Quero ver e administrar os links que criei
  Para não depender de um endereço com chave

  @FT-036
  Cenário: Listar somente os meus links, do mais novo para o mais antigo
    Dado que criei 2 links e outra conta criou 1
    Quando listo os meus links
    Então recebo os meus 2 links, o mais novo primeiro

  @FT-036
  Cenário: Conta sem links
    Quando listo os meus links
    Então a lista vem vazia

  @FT-036
  Esquema do Cenário: Paginar a lista
    Dado que criei 21 links e outra conta criou 0
    Quando listo a página <página>
    Então recebo <quantos> links e há mais é "<mais>"

    Exemplos:
      | página | quantos | mais |
      | 1      | 20      | sim  |
      | 2      | 1       | não  |

  @FT-037
  Esquema do Cenário: Não revelar o link de outra conta
    Dado que criei 1 links e outra conta criou 1
    Quando tento <operação> o link da outra conta
    Então a resposta da lista é 404
    E o link da outra conta continua ativo

    Exemplos:
      | operação  |
      | consultar |
      | invalidar |

  @FT-036
  Cenário: Listar exige sessão
    Quando listo os links sem sessão
    Então a resposta da lista é 401
