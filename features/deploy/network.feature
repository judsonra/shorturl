# language: pt
@FT-015 @deploy
Funcionalidade: Implantação em rede compartilhada

  Cenário: Isolar credenciais e portas internas
    Quando valido o Compose com as variáveis de exemplo
    Então a aplicação usa apenas a rede de infraestrutura sem publicar portas
    E as credenciais de migração ficam separadas

  Cenário: Operação local sem infraestrutura externa
    Quando valido o Compose de desenvolvimento
    Então a única porta publicada usa loopback

  @BUG-001 @regressao
  Cenário: Declarar a capacidade do pool uma vez
    Quando valido o Compose com as variáveis de exemplo
    Então o pool usa o limite configurado

  @FT-018
  Cenário: Preservar os dados locais ao recriar o PostgreSQL
    Quando valido o Compose de desenvolvimento
    Então o diretório de dados do PostgreSQL usa um volume nomeado

  @FT-023
  Cenário: Restringir privilégios das réplicas
    Quando valido o Compose com as variáveis de exemplo
    Então as réplicas usam raiz somente leitura, descartam todas as capacidades e proíbem novos privilégios

  @FT-016
  Cenário: Verificar a saúde das réplicas
    Quando valido o Compose com as variáveis de exemplo
    Então o Compose executa o healthcheck da aplicação a cada 30 segundos
