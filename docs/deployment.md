# Operação do ShortURL

## Desenvolver sem infraestrutura externa

Execute `docker compose -f compose.dev.yaml up --build` e acesse http://localhost:8080. O volume nomeado `shorturl-dev_pgdata` persiste após parar e recriar o container. Evite `down -v`, pois remove os volumes do projeto. Para migrar uma instalação antiga em tmpfs, faça pg_dump antes de parar o banco e valide a restauração em outro container antes de substituir o original. A rede é própria e o comando não utiliza a conexão de produção.

## Preparar a implantação

1. Confirme a rede externa compartilhada, os aliases DNS de Caddy e PostgreSQL, os backups e a restauração do novo banco. Reserve o alias shorturl para esta aplicação. Os serviços da rede devem ser confiáveis, pois podem alcançar as portas internas. O usuário administrativo deve verificar privilégios públicos dos demais bancos da instância antes de criar logins.
2. Com autorização, abra o psql como administrador e revise e aplique uma vez `deploy/postgres/provisioning.sql.example`. O script solicita duas senhas interativamente.
3. Crie um .env privado a partir de .env.example, com permissões 0600, substituindo os exemplos. Codifique caracteres reservados das credenciais nas URLs e configure o hostname coberto pelo certificado do banco. Para CA privada, monte o arquivo somente para leitura nos dois serviços e indique sslrootcert na URL. Defina PUBLIC_BASE_URL com HTTPS e o domínio definitivo antes de compartilhar links. Defina APP_VERSION com uma versão exclusiva e confira `docker compose config --quiet`.
4. Após aprovação da janela e backup, execute `docker compose build shorturl` e `docker compose --profile migration run --rm migrate`. Aplique `deploy/postgres/permissions.sql.example` com psql no banco shorturl como proprietário. Confira permissões a cada mudança de schema.
5. Execute `docker compose up -d shorturl` e confira `docker compose ps`. Para adicionar réplicas, use `docker compose up -d --scale shorturl=3 shorturl`. Reserve conexões para todas as réplicas e demais serviços. Mantenha a tag anterior para rollback do aplicativo com schema compatível. Em caso de incompatibilidade, planeje restauração do backup em banco separado antes da troca.
6. Adapte o host do Caddyfile.example ao DNS público e incorpore o bloco ao Caddyfile existente. Valide com caddy validate antes de recarregar. O Caddy encaminha apenas a porta 8080 e consulta o DNS do Docker a cada 10 segundos. Health checks passivos dependem do tráfego. O endereço de TRUSTED_PROXY precisa corresponder ao Caddy na rede, inclusive após recriação dos containers.

## Monitorar

Acrescente a entrada de scrape-config.yml à lista scrape_configs existente e registre alerts.yml em rule_files. Valide com promtool antes da recarga. Confira um alvo na porta 9090 por réplica. Importe deploy/grafana/dashboards/shorturl.json e selecione a fonte Prometheus. O painel mede disponibilidade de coleta. Use /health/ready na rede privada para verificar também o banco. Ajuste os alertas ao tráfego e configure o encaminhamento no Alertmanager existente. O DNS remove réplicas desativadas, portanto o alerta de réplica cobre os alvos ainda anunciados. O status 499 nas métricas indica que o visitante desistiu antes da resposta e não conta como falha de banco nem erro 5xx.

Os arquivos de deploy são exemplos para integração manual. Não substitua configurações existentes.

## English

### Local development

Run `docker compose -f compose.dev.yaml up --build` and open http://localhost:8080. The named volume `shorturl-dev_pgdata` survives container recreation. Avoid `down -v`, which deletes project volumes. When upgrading from tmpfs, dump the live database and verify a restore in a separate container before stopping the original. The development network and database are separate from production.

### Deployment checklist

1. Verify the external network, DNS aliases for Caddy and PostgreSQL, backups and a test restore of the new database. Reserve the shorturl network alias. Only trusted services should share the network because they can reach internal ports. Review public privileges on existing databases before creating roles.
2. With approval, review and run `deploy/postgres/provisioning.sql.example` once as an administrator using psql. Enter the two passwords interactively.
3. Create a private .env file from .env.example with mode 0600. Replace all sample values, URL-encode reserved characters in credentials and use a database hostname covered by its certificate. For a private CA, mount the certificate read-only in both services and set sslrootcert in both connection URLs. Set PUBLIC_BASE_URL to the final HTTPS origin before sharing links. Choose a unique APP_VERSION and check `docker compose config --quiet`.
4. After approving the deployment window and confirming the backup, run `docker compose build shorturl` and `docker compose --profile migration run --rm migrate`. Apply `deploy/postgres/permissions.sql.example` with psql as the owner of the shorturl database. Recheck permissions after schema changes.
5. Start with `docker compose up -d shorturl` and verify with `docker compose ps`. Use `docker compose up -d --scale shorturl=3 shorturl` for three replicas. Budget connections across all replicas and other clients. Keep the previous image tag for rollback with a compatible schema. If incompatible, plan a backup restore into a separate database before switching.
6. Adapt the hostname in Caddyfile.example and add the block to the existing Caddyfile. Run `caddy validate` before reloading. Caddy proxies port 8080 and refreshes Docker DNS every 10 seconds. Passive checks need traffic. Confirm TRUSTED_PROXY still resolves to Caddy after container recreation.

### Monitoring

Add the job in scrape-config.yml to the existing scrape_configs and include alerts.yml under rule_files. Check with promtool before reloading. Verify one target on port 9090 per replica. Import deploy/grafana/dashboards/shorturl.json and choose the Prometheus data source. The dashboard measures scrape availability. Use /health/ready on the internal network to check database access as well. Tune thresholds and route notifications through the existing Alertmanager. DNS drops removed replicas, so the replica alert only covers advertised targets. Status 499 in the metrics means the client left before the response. It does not count as a database failure or a 5xx error.

These examples are intended for manual integration. Preserve existing configurations.
