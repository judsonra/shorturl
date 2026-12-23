# language: pt
@FT-045 @deploy
Funcionalidade: Identidade visual da tela de login
  Como responsável pela instalação
  Quero aplicar a marca do ShortURL no provedor de identidade com um playbook
  Para recriar a tela de login sem configurar nada à mão

  Cenário: Aplicar a marca numa organização sem marca própria
    Dado uma organização sem marca própria
    Quando executo o playbook da marca
    Então a tela de login fica com as cores, os logos e os textos do ShortURL

  Cenário: Repetir a execução sem alterar nada
    Dado uma organização que já recebeu a marca
    Quando executo o playbook da marca
    Então nada é gravado no provedor

  Cenário: Simular antes de aplicar
    Dado uma organização sem marca própria
    Quando executo o playbook da marca em modo de simulação
    Então as pendências são informadas
    E nada é gravado no provedor

  Cenário: Preservar outros textos da organização
    Dado uma organização com um texto próprio em outra tela
    Quando executo o playbook da marca
    Então o texto próprio continua lá

  Esquema do Cenário: Recusar uma execução incompleta
    Dado uma organização sem marca própria
    Quando executo o playbook da marca <condição>
    Então a execução falha informando "<mensagem>"
    E nada é gravado no provedor

    Exemplos:
      | condição                    | mensagem                   |
      | sem token                   | token                      |
      | sem o endereço do provedor  | zitadel_url                |
      | com organização inexistente | organização não encontrada |
