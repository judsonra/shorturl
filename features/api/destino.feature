# language: pt
@FT-038
Funcionalidade: Proteger visitantes contra phishing e malware
  Esquema do Cenário: Conferir o destino antes de salvar
    Dado que entrei e a verificação indica "<resultado>"
    Quando tento encurtar no idioma "<idioma>"
    Então a criação responde <status> com "<mensagem>" e só salva em caso de sucesso

    Exemplos:
      | resultado     | idioma | status | mensagem              |
      | livre         | pt-BR  | 201    |                       |
      | phishing      | pt-BR  | 403    | Pedido recusado.      |
      | malware       | en     | 403    | Request refused.      |
      | indisponível  | pt-BR  | 503    | Serviço indisponível. |
      | inválido      | en     | 503    | Service unavailable.  |
      | sem chave     | pt-BR  | 201    |                       |

  Esquema do Cenário: Reavaliar links ativos sem consultar durante o acesso
    Dado que tenho um link ativo que passou a ter resultado "<resultado>"
    Quando ocorre a revisão periódica
    Então o link responde <status> sem nova consulta

    Exemplos:
      | resultado    | status |
      | phishing     | 410    |
      | malware      | 410    |
      | livre        | 302    |
      | indisponível | 302    |
