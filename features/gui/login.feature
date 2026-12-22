# language: pt
@gui
Funcionalidade: Entrar e sair pelo navegador
  @FT-026 @FT-029
  Cenário: Entrar e sair
    Dado que abri o encurtador
    Quando escolho entrar
    Então vejo o meu nome e a opção de sair
    Quando escolho sair
    Então volto a ver a opção de entrar

  @FT-027
  Cenário: Falha no login
    Quando o login volta com falha
    Então vejo que não foi possível entrar
