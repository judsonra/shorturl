# language: pt
@gui
Funcionalidade: Meus links no navegador
  @FT-036 @FT-037
  Cenário: Encontrar e abrir um link criado
    Dado que abri o encurtador
    Quando crio um link de um dia
    E abro a lista dos meus links
    Então vejo o link criado na lista
    Quando abro os detalhes desse link
    Então vejo o contador zerado

  @FT-036
  Cenário: Pedir login para ver a lista
    Quando abro a lista sem entrar
    Então vejo o convite para entrar no lugar do formulário
