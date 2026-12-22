# language: pt
@gui
Funcionalidade: Criar e acompanhar endereços no navegador
  Contexto:
    Dado que abri o encurtador

  @FT-004
  Esquema do Cenário: Conferir o vencimento escolhido
    Quando encurto com validade "<prazo>"
    Então o resultado mostra o vencimento correspondente a "<prazo>"

    Exemplos:
      | prazo         |
      | 1 dia         |
      | 1 semana      |
      | 1 mês         |
      | 6 meses       |
      | 1 ano         |
      | 2 anos        |
      | Personalizado |

  @FT-002 @FT-004
  Esquema do Cenário: Corrigir o prazo personalizado
    Quando tento encurtar com data personalizada <data>
    Então o formulário informa "Escolha uma data futura de até 2 anos."

    Exemplos:
      | data                |
      | vazia               |
      | no passado          |
      | acima de dois anos  |

  @FT-002
  Cenário: Enviar sem endereço
    Quando envio o formulário vazio
    Então o formulário informa "Informe um endereço completo com http:// ou https://."

  @FT-002
  Cenário: Mostrar a recusa do servidor
    Quando tento encurtar um endereço de loopback
    Então o formulário informa "URL ou validade inválida."

  @FT-025
  Cenário: Perder a conexão durante a criação
    Dado que a conexão falhará na criação
    Quando crio um link de um dia
    Então o formulário informa "Confira sua conexão e tente novamente."

  @FT-009
  Cenário: Orientar sobre a cota esgotada
    Dado que a criação atingiu a cota
    Quando crio um link de um dia
    Então o formulário informa "Limite atingido. Tente no próximo minuto."

  @FT-011
  Cenário: Lembrar o tema
    Quando escolho o tema escuro e recarrego
    Então o tema permanece escuro

  @FT-006
  Cenário: Atualizar os acessos na gestão
    Dado crio um link de um dia
    E abro a gestão do link
    E vejo o contador zerado
    Quando acesso o link uma vez e atualizo a gestão
    Então vejo um acesso com data e hora

  @FT-005
  Cenário: Desistir da invalidação
    Dado crio um link de um dia
    E abro a gestão do link
    Quando cancelo a invalidação
    Então o link continua ativo e redireciona

  @FT-005
  Cenário: Revisitar a gestão após invalidar
    Dado crio um link de um dia
    E abro a gestão do link
    Quando confirmo a invalidação
    E o estado muda para invalidado
    Então ao recarregar vejo "Invalidado" sem opção de invalidar

  @FT-004
  Cenário: Consultar gestão após expirar
    Dado crio um link de um dia
    Quando abro a gestão após o vencimento
    Então vejo "Expirado" sem opção de invalidar

  @FT-010
  Cenário: Copiar manualmente
    Dado crio um link de um dia
    Quando o navegador bloqueia a cópia do link
    Então o endereço curto aparece selecionado para cópia manual

  @FT-001
  Cenário: Criar outro link
    Dado crio um link de um dia
    Quando escolho encurtar outro link
    Então posso criar um novo endereço a partir do formulário vazio

  @FT-002 @BUG-007 @regressao
  Cenário: Encurtar um domínio com acento
    Quando encurto "https://ação.com.br/doc" e abro a gestão
    Então a gestão mostra "https://ação.com.br/doc" como URL original
