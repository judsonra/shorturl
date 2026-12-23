# language: pt
@gui @FT-044
Funcionalidade: Reconhecer o código de redirecionamento no fundo do site
  Cenário: Ver o 302 em diferentes notações mesmo após falha no login
    Quando o login volta com falha
    Então vejo que não foi possível entrar
    E o fundo apresenta as treze representações corretas de 302
    E as representações descem em colunas verticais densas

  Cenário: Ler e interagir com a página do celular ao computador
    Dado que abri o encurtador sem entrar
    Então a marca é discreta e não interfere na navegação em ambos os temas
