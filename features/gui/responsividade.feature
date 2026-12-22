# language: pt
@gui @FT-043
Funcionalidade: Usar o site do celular ao computador
  Cenário: Navegar sem entrar, inclusive após erro de login
    Quando o login volta com falha
    Então vejo o convite para entrar no lugar do formulário
    E uso "convite" sem rolagem horizontal de 320 a 1920 pixels
    Quando acesso a página pública "/privacy" sem entrar
    Então uso "privacidade" sem rolagem horizontal de 320 a 1920 pixels
    Quando acesso a página pública "/terms" sem entrar
    Então uso "termos" sem rolagem horizontal de 320 a 1920 pixels
    Quando acesso a página pública "/abuse" sem entrar
    Então uso "denuncia" sem rolagem horizontal de 320 a 1920 pixels

  Cenário: Escolher a validade e corrigir uma data inválida
    Dado que abri o encurtador
    Então uso "inicio" sem rolagem horizontal de 320 a 1920 pixels
    Dado escolhi a validade personalizada
    Quando tento criar um link para 31 de fevereiro
    E abro o seletor de validade após o erro
    Então uso "validade" sem rolagem horizontal de 320 a 1920 pixels

  @regressao @BUG-026
  Cenário: Consultar a lista no celular e a tabela ampla no computador
    Dado que abri o encurtador
    Quando crio um link de um dia
    Então posso acessar a gestão pelo resultado
    E uso "resultado" sem rolagem horizontal de 320 a 1920 pixels
    Quando abro a lista dos meus links
    Então vejo o link criado na lista
    E uso "links" sem rolagem horizontal de 320 a 1920 pixels
    Quando peço a exclusão da linha
    Então uso "excluir-links" sem rolagem horizontal de 320 a 1920 pixels
    Quando cancelo o diálogo e consulto a gestão
    Então vejo o contador zerado
    E uso "gestao" sem rolagem horizontal de 320 a 1920 pixels
    Quando peço para invalidar o link
    Então uso "invalidar" sem rolagem horizontal de 320 a 1920 pixels

  Cenário: Conferir a exclusão da conta em inglês no tema escuro
    Dado que abri o encurtador
    Quando aceito o primeiro aviso de exclusão em "en"
    Então uso "excluir-conta" sem rolagem horizontal de 320 a 1920 pixels
