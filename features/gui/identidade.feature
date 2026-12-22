# language: pt
@gui @FT-038
Funcionalidade: Reconhecer o 12e.link
  Cenário: Identificar o serviço mesmo com erro de login
    Quando o login volta com falha
    Então vejo que não foi possível entrar
    E reconheço o 12e.link no cabeçalho e na aba
    E vejo a origem do nome em português

  Cenário: Consultar a origem em inglês no tema escuro em tela estreita
    Dado que abri o encurtador sem entrar
    Quando escolho inglês e o tema escuro em uma tela de 320 pixels
    Então reconheço o 12e.link no cabeçalho e na aba
    E vejo a origem do nome em inglês sem rolagem horizontal

  @regressao @BUG-008
  Cenário: Ler o subtítulo sobre o fundo do cabeçalho no tema claro
    Dado que abri o encurtador sem entrar
    Então o subtítulo do cabeçalho tem contraste de pelo menos 4,5 para 1
