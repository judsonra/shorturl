# language: pt
@gui @FT-004 @regressao @BUG-023
Funcionalidade: Datas no idioma escolhido no site
  Contexto:
    Dado que abri o encurtador
    E escolhi a validade personalizada

  Cenário: Trocar o idioma preservando o vencimento
    Quando digito o vencimento de 5 de março do próximo ano às 14h07 e escolho inglês
    Então o campo mostra o mês antes do dia e o ano com quatro dígitos
    E ao criar o link vejo esse vencimento em inglês e depois em português

  Cenário: Corrigir uma data inexistente
    Quando tento criar um link para 31 de fevereiro
    Então o formulário informa "Escolha uma data futura de até 2 anos."
    Quando mudo o formulário para inglês
    Então o formulário informa "Choose a future date within 2 years."

  Cenário: Escolher o prazo sem digitar no tema escuro
    Quando escolho 5 de março do próximo ano às 14h07 pelo seletor no tema escuro
    Então o campo mostra o dia antes do mês e não há rolagem horizontal
