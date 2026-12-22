# language: pt
@gui
Funcionalidade: Entrar e sair pelo navegador
  @FT-026 @FT-029
  Cenário: Entrar e sair
    Dado que abri o encurtador sem entrar
    Quando escolho entrar
    Então vejo o meu nome e a opção de sair
    Quando escolho sair
    Então volto a ver a opção de entrar

  @FT-027
  Cenário: Falha no login
    Quando o login volta com falha
    Então vejo que não foi possível entrar

  @FT-032
  Cenário: Convidar a entrar antes de criar
    Dado que abri o encurtador sem entrar
    Então vejo o convite para entrar no lugar do formulário

  @FT-039
  Cenário: Cancelar e depois confirmar a exclusão
    Dado que abri o encurtador sem entrar
    Quando escolho entrar
    E cancelo a exclusão da conta
    Então vejo o meu nome e a opção de sair
    Quando confirmo a exclusão da conta
    Então volto a ver a opção de entrar

  @FT-042
  Esquema do Cenário: Exigir a palavra exata após repetir o aviso de exclusão
    Dado que abri o encurtador sem entrar
    Quando escolho entrar
    E aceito o primeiro aviso de exclusão em "<idioma>"
    Então vejo o mesmo aviso e só posso excluir com "<palavra>" exatamente
    Quando cancelo a segunda confirmação
    Então vejo o meu nome e a opção de sair
    Quando aceito o primeiro aviso de exclusão em "<idioma>"
    Então o campo de confirmação está vazio e a exclusão bloqueada

    Exemplos:
      | idioma | palavra |
      | pt-BR  | EXCLUIR |
      | en     | DELETE  |
