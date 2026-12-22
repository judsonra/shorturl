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

  @FT-042
  Cenário: Cancelar e depois confirmar a exclusão individual
    Dado que abri o encurtador
    Quando crio um link de um dia
    E abro a lista dos meus links
    Então vejo a tabela de links com datas, acessos e situação
    Quando peço a exclusão da linha e cancelo
    Então vejo o link criado na lista
    Quando peço a exclusão da linha
    Então só posso confirmar após sete segundos e a lista fica vazia

  @FT-042
  Cenário: Excluir dois links selecionados
    Dado que abri o encurtador
    Quando crio um link de um dia
    E volto ao formulário para criar outro
    E crio um link de um dia
    E abro a lista dos meus links
    E seleciono dois links e peço a exclusão
    Então só posso confirmar após sete segundos e a lista fica vazia
