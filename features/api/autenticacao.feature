# language: pt
Funcionalidade: Login social
  Como visitante
  Quero entrar com a minha conta de um provedor de identidade
  Para administrar os meus links sem criar outra senha

  @FT-026
  Cenário: Iniciar o login
    Quando inicio o login
    Então sou enviado ao provedor com código, PKCE, estado e nonce

  @FT-026
  Cenário: Concluir o login
    Quando entro com uma conta válida
    Então volto à página inicial com uma sessão protegida
    E consulto o meu nome e e-mail

  @FT-027
  Esquema do Cenário: Recusar retorno que não confere
    Quando o provedor me devolve com <problema>
    Então volto à página inicial com aviso de falha e sem sessão

    Exemplos:
      | problema                    |
      | estado diferente            |
      | nenhum login iniciado       |
      | código recusado             |
      | nonce diferente             |
      | token de outra aplicação    |
      | token vencido               |
      | acesso negado pela pessoa   |

  @FT-028
  Cenário: Sessão vencida
    Dado que entrei com uma conta válida
    Quando a sessão vence
    Então a consulta da minha conta retorna 401

  @FT-029
  Cenário: Sair
    Dado que entrei com uma conta válida
    Quando saio
    Então a sessão deixa de valer no servidor
    E recebo o endereço para encerrar a sessão no provedor

  @FT-029
  Cenário: Outro site não consegue encerrar a sessão
    Dado que entrei com uma conta válida
    Quando um pedido de saída chega de outra origem
    Então a resposta é 403 e a sessão continua válida

  @FT-030
  Cenário: Provedor fora do ar não derruba os links
    Dado que o provedor de identidade está fora do ar
    Quando inicio o login
    Então volto à página inicial com aviso de falha e sem sessão
    E os links curtos continuam redirecionando

  @FT-031
  Cenário: Login não configurado
    Dado que o serviço está sem provedor de identidade
    Então a consulta da minha conta retorna 404
