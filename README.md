# FlowSpec

O FlowSpec valida e executa cenários HTTP pela linha de comando ou por uma interface local.
Veja o [piloto local](docs/08-piloto.md) para testar CRUD, autenticação e pagamentos simulados com dados descartáveis.


## Instalação no Linux amd64 (M6.2)

Baixe o artefato `flowspec-linux-amd64` de uma execução bem-sucedida do workflow **Distribuição Linux** no GitHub Actions. Extraia o ZIP e abra o terminal na pasta que contém `SHA256SUMS`. O executável inclui a interface e o SQLite. Para usá-lo, basta ter Linux x86-64.

```sh
sha256sum -c SHA256SUMS &&
  install -Dm755 flowspec-linux-amd64 "$HOME/.local/bin/flowspec"
"$HOME/.local/bin/flowspec" --version
"$HOME/.local/bin/flowspec" start
```

Confirme que os dois arquivos passaram na verificação. Abra o endereço impresso no terminal e mantenha o link privado, pois ele contém o token da sessão. Se a porta estiver ocupada, use `start --port 9091`. Encerre com Ctrl+C.

Para atualizar, encerre o servidor e repita a instalação. Para desinstalar, remova `~/.local/bin/flowspec`. O histórico permanece em `${XDG_STATE_HOME:-$HOME/.local/state}/flowspec`.

## Gerar e testar a distribuição

Na raiz do projeto em Linux amd64, use Go 1.26.8, Node.js 22.16.0 com npm, Python 3 e curl.

```sh
./scripts/build.sh
./scripts/check-release.sh
```

A pasta `dist/` contém o executável, o inventário CycloneDX `flowspec.cdx.json` e os hashes SHA-256. O inventário cobre os módulos ligados ao binário Go e as dependências de produção do lockfile da interface. O teste usa uma instalação temporária, um banco isolado e a porta local 19431.

## Desenvolvimento

Implementação inicial do [roadmap](docs/07-roadmap.md). O pacote Go `internal/manifest` oferece `manifest.Parse(io.Reader)` para ler e validar o [manifesto v1](docs/03-manifesto.md). O resultado contém o SHA-256 dos bytes originais. Entradas inválidas retornam `*manifest.ParseError`.

Com Go 1.26.8, execute os testes na raiz do projeto.

```sh
go test ./...
go test ./internal/manifest -run TestUsers -v
```

O segundo comando valida [o exemplo de usuários](examples/users.yaml) sem executar requisições. O [perfil local](examples/local.yaml) é um arquivo separado.

## Executor HTTP (M1.2)

O pacote `internal/executor/http` implementa `engine.Executor`. Crie uma instância com `httpexecutor.New(ctx, env)` e passe uma `engine.ResolvedRequest` para `Execute`. A integração com o compilador e a CLI fica para as próximas etapas.

O ambiente define a URL base e os headers padrão. Loopback e redes privadas exigem autorização explícita. O executor verifica os endereços resolvidos e fixa o primeiro IP para a vida da instância. Cada chamada abre uma conexão, sem proxy de ambiente, redirects automáticos ou compartilhamento de cookies.

O timeout padrão é de 5 s e o máximo é de 60 s. O limite de 1 MiB vale para o corpo descomprimido. São aceitas respostas sem compressão e gzip. Status HTTP de erro continuam disponíveis para avaliação pelas assertions.

Os testes de integração usam servidores temporários em loopback.

```sh
go test -v ./internal/executor/http
```

## Dependências e templates (M2.1)

Crie um `variable.Context` por execução com as variáveis declaradas, apenas os segredos autorizados, a seed e o ID da execução. `planner.Build` valida as referências e ordena os cenários pelo algoritmo de Kahn. Em caso de empate, prevalece a ordem de declaração. O planejamento não envia requisições.

`engine.ExecuteStep` resolve templates, envia uma requisição e chama o avaliador fornecido. As capturas só são publicadas quando a avaliação e todas as extrações por JSON Pointer passam.

## Assertions e limpeza automática (M2.2)

Passe o manifesto validado, um contexto de variáveis novo e o executor autorizado para `runner.Run(ctx, m, vars, executor)`. O planejamento e a compilação CEL ocorrem antes da primeira requisição. Erros nessa fase são retornados diretamente. Consulte `Result.Status`, `Result.Scenarios` e `Result.Cleanup` para verificar o resultado da execução.

As regras disponíveis são `status`, `exists`, `equals`, `header_equals` e `cel`. O avaliador distingue um campo ausente de um campo com valor nulo. A comparação estrutural de JSON preserva a precisão decimal. Expressões CEL devem resultar em booleano e têm limites de 4.096 caracteres e 10.000 unidades de custo.

Uma divergência produz `FAILED`. Erros técnicos produzem `ERROR`. Dependentes ficam `BLOCKED` e cenários independentes continuam. A limpeza segue a ordem declarada e tem um prazo próprio de 30 segundos, inclusive após cancelamento. Uma captura indisponível gera `SKIPPED` na limpeza. Uma falha de limpeza eleva o resultado global para `ERROR`.

O teste a seguir executa o CRUD de usuários em um servidor local, incluindo o cadastro duplicado com status esperado 409 e o DELETE automático.

```sh
go test -v ./internal/engine -run TestUsersCRUD
```

## Expansão de cenários (M3.1)

`runner.Run` mantém o fluxo original. Para visualizar os casos adicionais sem enviar requisições, use `planner.Expand`. O plano mantém os templates e registra as mutações em `Origins`. O corpo é alterado após a resolução das variáveis. Cada caso roda antes do cenário base, avalia apenas o `expected_status` declarado e não publica capturas.

No [exemplo de usuários](examples/users.yaml), a regra `required` remove o nome e `min_length` com limite 3 envia dois caracteres. Ambas esperam HTTP 400. As demais regras testam um caractere acima de `max_length`, um inteiro abaixo de `minimum` ou um acima de `maximum`.

Para executar, use `runner.RunExpanded` com `Enabled` e `Disposable` ativos. A função `ExecuteIsolated` fornecida pelo chamador deve criar e descartar uma fixture independente por caso. O teste abaixo usa um servidor local por caso e verifica que um cadastro aceito indevidamente não afeta o CRUD original.

```sh
go test -v ./internal/engine -run TestUsersExpansion
```

## CLI (M3.2)

Compile o binário no Linux e confira o plano antes de executar.

```sh
go build -o /tmp/flowspec ./cmd/flowspec
/tmp/flowspec validate examples/users.yaml
/tmp/flowspec plan examples/users.yaml --env examples/local.yaml
/tmp/flowspec plan examples/users.yaml --env examples/local.yaml --expand
```

`validate` verifica o manifesto, as dependências, as regras de expansão e as expressões CEL. Informe também `--env` se houver referências a segredos. O perfil autoriza a leitura de variáveis do processo por `allowed_secrets`. Um header pode usar `Bearer ${env.API_TOKEN}` quando `API_TOKEN` estiver autorizado e definido. Os campos opcionais `allow_loopback` e `allow_private` ficam desativados por padrão.

`plan` não faz requisições nem resolve DNS. Exibe a origem HTTP, a ordem, os métodos, as dependências e o orçamento máximo de requisições. `--expand` inclui os casos gerados apenas na previsão. A execução expandida permanece na API Go, que exige um adaptador de isolamento.

Com uma API de teste compatível em `127.0.0.1:8080`, o comando abaixo cria, altera e exclui dados. POST, PUT, PATCH e DELETE exigem confirmação, inclusive no cleanup.

```sh
/tmp/flowspec run examples/users.yaml --env examples/local.yaml --confirm-write --report json
```

Use `--report json` para saída estruturada em stdout. Diagnósticos vão para stderr. O resumo omite os headers, os corpos e as capturas. O bloqueio no diretório de estado do usuário impede execuções simultâneas. Ctrl+C cancela a execução e permite a tentativa de limpeza.

| Código | Resultado |
|---|---|
| 0 | Validação, plano ou execução bem-sucedida |
| 1 | Falha de assertion |
| 2 | Configuração inválida ou confirmação ausente |
| 3 | Erro técnico ou falha de limpeza |
| 130 | Cancelamento |

## Histórico local (M4.1)

O comando `run` registra as execuções no SQLite em `$XDG_STATE_HOME/flowspec/history.db`. Sem essa variável, o caminho padrão é `~/.local/state/flowspec/history.db`. Os comandos `validate` e `plan` não criam o banco.

```sh
/tmp/flowspec history
/tmp/flowspec history --report json
/tmp/flowspec history --prune
```

A listagem mostra data UTC, ID, estado e código de erro. A retenção automática após cada execução remove registros concluídos com mais de 30 dias ou fora dos 1.000 mais recentes. A opção `--prune` aplica essa mesma política imediatamente. Execuções ativas são preservadas.

O histórico guarda uma cópia sanitizada do manifesto declarado, um resumo do plano, a origem HTTP, hashes, seed, resultados por cenário e assertion e eventos. O manifesto pode conter dados literais das fixtures. Use dados sintéticos e referências `${env.NOME}` para credenciais. Os valores resolvidos de headers, as capturas e os corpos recebidos da API não são registrados.

Se o processo for interrompido, o próximo `run` ou `history` que obtiver o bloqueio marca os registros pendentes em `RUNNING` como `ERROR` com código `INTERRUPTED`. Nenhuma operação HTTP é repetida. Verifique a API de teste caso a interrupção tenha ocorrido antes do cleanup.

## Relatórios e replay (M4.2)

Use `history` para obter o ID e exportar uma execução concluída sem enviar requisições à API.

```sh
/tmp/flowspec history
/tmp/flowspec report RUN_ID --format json > resultado.json
/tmp/flowspec report RUN_ID --format junit > resultado.xml
```

Substitua `RUN_ID` pelo identificador exibido. O JSON inclui a ordem do plano, dependências, status HTTP, duração, resultados das assertions e cleanup. Em caso de falha, `failures` lista os cenários ancestrais em ordem e orientações para preparar a fixture. O JUnit agrupa cenários e limpeza na mesma suíte e representa bloqueios como testes ignorados. Os relatórios omitem corpos, credenciais, headers e valores capturados. Registros anteriores ao M4.2 não incluem o status HTTP observado.

Também é possível gerar a saída durante `run` ou `replay` com `--report json` ou `--report junit`. Esses comandos mantêm o código de saída da execução. O comando `report` retorna zero se a exportação for bem-sucedida, mesmo quando o teste falhou.

### Reexecutar com dados novos

```sh
/tmp/flowspec replay RUN_ID --env examples/local.yaml --confirm-write
```

O replay recompila o manifesto armazenado e gera nova seed, novo ID e novas capturas. O campo `parent_run_id` vincula a execução à original enquanto ela estiver no histórico. Confirme escritas novamente. O perfil é opcional apenas quando o histórico contém uma origem reutilizável sem headers, segredos ou caminho base adicional. Para registros do M4.1, informe `--env`. As credenciais vêm do ambiente atual.

O replay recusa snapshots com valores removidos. Nesse caso, use `run` com o arquivo original. Em um perfil descartável, `--exact-inputs` repete somente os valores dos geradores da execução de referência. As respostas, credenciais e o estado externo da API podem mudar.

## Interface local e API (M5.1)

O binário inclui a interface React compilada. Para iniciar o servidor com o perfil de exemplo, execute os comandos abaixo na raiz do projeto.

```sh
go build -o /tmp/flowspec ./cmd/flowspec
/tmp/flowspec start --port 9090 --env examples/local.yaml
```

Abra o link completo impresso no terminal. Ele contém a chave da sessão no fragmento da URL. Não compartilhe o link. A interface guarda a chave na aba e remove o fragmento da barra de endereços. O servidor escuta somente em `127.0.0.1`. Para encerrar, use Ctrl+C.

1. Selecione o ambiente. Sem `--env`, edite o perfil sugerido ou importe um YAML em **+ Ambiente**. Perfis com `allowed_secrets` precisam ser autorizados pelo terminal com `--env`.
2. Cole um manifesto ou importe `examples/users.yaml`. Use **Gerar plano** para validar sem chamar a API alvo.
3. Confira destino, métodos, dependências e limpeza. A prévia de expansão é informativa. Edite o manifesto ou troque de ambiente para descartar o plano.
4. Com uma API de teste disponível no endereço selecionado, confirme as escritas quando necessário e use **Executar plano**. A interface acompanha os eventos até o término e permite baixar JSON e JUnit.

Perfis importados e planos ficam em memória durante a sessão. Os planos expiram em 15 minutos e são consumidos uma vez. A CLI e a interface usam o mesmo histórico SQLite e o mesmo bloqueio de execução.

### Desenvolvimento do frontend

Com Node.js 22 e npm, atualize os arquivos incorporados após modificar `web/src`.

```sh
cd web
npm ci
npm run build
cd ..
go build -o /tmp/flowspec ./cmd/flowspec
```

O código em `web/dist` acompanha o repositório para permitir o build Go sem Node.js. A interface não depende de CDN.

## Progresso e cancelamento (M5.2)

Durante uma execução, a interface acompanha os eventos em tempo real. A barra conta todas as etapas concluídas, incluindo a limpeza. Os contadores se referem aos cenários principais. Abra cada item para consultar método, dependências, duração, status HTTP e assertions. As comparações de conteúdo exibem o resultado da comparação sem revelar o valor do campo. Dados anteriores ao M5.2 podem não ter detalhes de expectativa.

**Cancelar execução** interrompe a requisição atual, cancela os cenários pendentes e mantém a tentativa de limpeza com prazo próprio de 30 segundos. Uma falha na limpeza pode levar o resultado final a `ERROR`. Fechar a aba não cancela a execução. Para acompanhar novamente, abra o registro no histórico. O botão de cancelamento está disponível apenas para execuções iniciadas pelo servidor atual. Para uma execução iniciada pela CLI, use Ctrl+C no terminal de origem.

A API mantém a autenticação pelo cabeçalho `X-FlowSpec-Token` nos dois endpoints.

- `GET /api/v1/runs/{id}/events` transmite `text/event-stream`. A interface envia `Last-Event-ID` na reconexão e recebe apenas os eventos posteriores. O servidor envia um comentário de manutenção a cada 15 segundos e retorna HTTP 204 quando o cursor já está no fim de uma execução encerrada.
- `POST /api/v1/runs/{id}/cancel` exige a mesma origem do servidor. HTTP 202 confirma a solicitação. Consulte `run.finished` para conhecer o resultado final.

## Segurança e histórico (M6.1)

O FlowSpec oculta credenciais conhecidas, campos sensíveis e parâmetros de consulta na cópia do manifesto salva no histórico. Para ocultar outros dados, adicione `redact_pointers` ao perfil de ambiente. Cada caminho usa JSON Pointer a partir da raiz do manifesto, com índices a partir de zero.

```yaml
redact_pointers:
  - /variables/customer_email
  - /scenarios/0/request/body/customer/email
```

A requisição continua usando os valores originais. A configuração vale para novas execuções e preserva os registros anteriores. Se o replay precisar de um valor ocultado, forneça o manifesto original.

O limite de 500 etapas inclui a limpeza. O executor limita os cabeçalhos a 64 KiB, a expansão de variáveis a 1 MiB por orçamento de substituições e as capturas acumuladas a 8 MiB. A API local exige `Content-Type: application/json` nas rotas que recebem JSON e rejeita requisições de escrita sem a origem da interface.
