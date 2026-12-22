# ShortURL
Use npm ci, npm test e npm run build. O diretório dist é incorporado no binário Go. Os testes de navegador precisam do servidor de teste isolado e TEST_BASE apontando para ele. Execute npm run e2e via harness Go para Chromium e Pixel 7. Com FULL_BROWSER=1 são incluídos WebKit, Firefox, iPhone e iPad após npx playwright install. Os relatórios de falhas contêm dados dos links de teste e devem permanecer privados.

O seletor EN/PT usa português brasileiro por padrão e salva a escolha no navegador. Mantenha o dicionário em src/i18n.ts sincronizado com os textos e erros da API. O prazo padrão é de dois anos. Os prazos de um mês, seis meses e um ano respeitam o calendário local.

## English

Run `npm ci`, `npm test` and `npm run build`. Go embeds the dist directory. Run `make test-e2e` from the repository root so the Go harness starts an isolated server, sets TEST_BASE and invokes npm run e2e for Chromium and Pixel 7. After running `npx playwright install` under web, use `FULL_BROWSER=1 make test-e2e` to add Firefox, WebKit, iPhone and iPad profiles. Failure reports contain test links and should remain private.

The EN/PT selector defaults to Brazilian Portuguese and saves the preference in the browser. Keep src/i18n.ts in sync with interface text and API errors. Links default to two years. One month, six months and one year use the local calendar.

## Cópia na rede local / Copying on a LAN

Em HTTP por IP, o navegador pode omitir a Clipboard API. Os dois botões tentam copiar a seleção durante o clique. Se o navegador bloquear a cópia, a página seleciona o endereço para cópia manual sem abrir uma janela. Use HTTPS para proteger os links de gestão.

On HTTP over a LAN IP, the browser may omit the Clipboard API. Both buttons try to copy the selection during the click. If blocked, the page selects the address inline for manual copying without a popup. Use HTTPS to protect management links.
