# language: pt
@gui @FT-040 @FT-041
Funcionalidade: Consultar regras e denunciar abuso sem entrar
  Cenário: Encontrar ajuda mesmo após falha de login
    Quando o login volta com falha
    Então o convite e o rodapé oferecem as três páginas públicas

  Esquema do Cenário: Ler diretamente e trocar o idioma em tela estreita
    Quando acesso a página pública "<rota>" sem entrar
    Então leio "<titulo>" e encontro "<conteudo>"
    Quando escolho inglês e o tema escuro em uma tela de 320 pixels
    Então leio "<title>" e encontro "<content>"
    E a página cabe na tela e oferece o contato "<canal>"

    Exemplos:
      | rota     | titulo                   | conteudo | title           | content  | canal       |
      | /privacy | Política de privacidade  | 14 dias  | Privacy policy  | 14 days  | privacidade |
      | /terms   | Termos de uso            | phishing | Terms of use    | phishing | abuse       |
      | /abuse   | Denunciar abuso          | motivo   | Report abuse    | reason   | abuse       |
