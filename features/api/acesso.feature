# language: pt
Funcionalidade: Só quem entrou cria e gerencia links
  Como responsável pelo serviço
  Quero que criar e gerenciar links exija uma conta
  Para conter o uso do encurtador em golpes

  @FT-032
  Esquema do Cenário: Recusar quem não entrou
    Quando tento <operação> sem sessão
    Então a resposta de acesso é 401

    Exemplos:
      | operação           |
      | criar um link      |
      | consultar um link  |
      | invalidar um link  |

  @FT-032
  Cenário: O redirecionamento continua público
    Dado um link criado por uma conta
    Quando um visitante sem sessão abre o link
    Então a resposta de acesso é 302

  @FT-033
  Cenário: Recusar criação vinda de outro site
    Quando outro site tenta criar um link com a minha sessão
    Então a resposta de acesso é 403

  @FT-034
  Cenário: A cota de criação vale para a conta em qualquer rede
    Dado uma cota de uma criação por minuto
    Quando a mesma conta cria links a partir de duas redes
    Então a resposta de acesso é 429

  @FT-035
  Cenário: Bloquear a conta que abusou
    Dado um link criado por uma conta
    Quando o operador bloqueia a conta desse link
    Então os links da conta retornam 410
    E a sessão da conta deixa de valer
    E a conta não consegue entrar de novo
