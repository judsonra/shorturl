# language: pt
@gui
Funcionalidade: Compartilhar e administrar links sem cadastro
  @FT-001 @FT-005 @FT-007 @FT-010 @FT-013
  Cenário: Ciclo de vida no navegador
    Dado que abri o encurtador
    Quando crio um link de um dia
    Então posso copiar os dois endereços
    Quando abro a gestão privada
    Então vejo o contador zerado
    Quando confirmo a invalidação
    Então o estado muda para invalidado

  @FT-002 @FT-011 @FT-012
  Cenário: Validação em diferentes telas
    Dado que abri o encurtador
    Quando alterno o tema e tento encurtar um endereço inválido
    Então vejo a orientação de correção sem rolagem horizontal

  @FT-008
  Cenário: Acesso sem chave
    Quando abro a gestão sem a chave
    Então vejo um aviso sobre o link privado

  @BUG-002 @regressao
  Cenário: Separar o ícone do conteúdo da URL
    Dado que abri o encurtador
    Então o ícone fica separado do exemplo e do endereço digitado

  @FT-004
  Cenário: Escolher validade em ordem crescente
    Dado que abri o encurtador
    Então os prazos aparecem em ordem crescente com dois anos selecionados

  @FT-017
  Cenário: Usar o site em inglês e retornar ao português
    Dado que abri o encurtador
    Quando escolho inglês e recarrego a página
    Então posso criar e gerenciar o link em inglês
    E posso voltar ao português sem sair da gestão

  @FT-019
  Cenário: Atualizar o idioma de um erro de gestão já exibido
    Quando abro uma gestão com chave inválida em inglês
    Então a recusa aparece em inglês e pode ser lida em português

  @FT-010 @BUG-003 @regressao
  Cenário: Copiar pela rede local sem a API moderna de área de transferência
    Dado que abri o encurtador sem a API moderna de cópia
    Quando crio um link de um dia
    Então copio o link e a gestão sem abrir uma janela

  @BUG-005 @regressao
  Cenário: Exibir o ícone do site na aba do navegador
    Dado que abri o encurtador
    Então a página declara um ícone que carrega como imagem
