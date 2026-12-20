# FlowSpec

O FlowSpec executa testes de APIs HTTP definidos em YAML. Você pode criar um registro, capturar o ID da resposta, usá-lo em outras requisições e excluir o registro ao final. A CLI e a interface web compartilham o motor de execução e o histórico local em SQLite.

**Comece aqui** · [Instalação](#instalação) · [Primeiro teste](#primeiro-teste) · [Interface web](#interface-web) · [Piloto com CRUD, autenticação e pagamentos](#piloto-local)

**Referência** · [Prompts de IA](#gerando-testes-com-inteligência-artificial) · [Manifesto](#manifesto-yaml) · [Ambientes e segredos](#ambientes-e-segredos) · [CLI](#linha-de-comando) · [Histórico e relatórios](#histórico-relatórios-e-replay) · [API local](#api-local) · [Segurança](#segurança-e-limites) · [Problemas comuns](#problemas-comuns) · [Desenvolvimento](#desenvolvimento)

## Instalação

A distribuição atual é para **Linux amd64** (`uname -m` deve mostrar `x86_64`). Escolha uma das opções. O executável inclui a interface React e o SQLite. Para usar o binário pronto, você pode dispensar Go, Node.js, Docker e servidor de banco de dados.

### Opção 1 — Binário pronto

1. Acesse o [workflow Distribuição Linux](https://github.com/rodolfoalvesg/spec-flow/actions/workflows/distribution.yml) e abra uma execução bem-sucedida da `main`.
2. Em **Artifacts**, baixe `flowspec-linux-amd64`. Se o artefato tiver expirado, use a opção 2.
3. Extraia o ZIP. Na pasta que contém `SHA256SUMS`, execute o bloco abaixo. A instalação só prossegue se os hashes do binário e do inventário de dependências conferirem.

```sh
sha256sum -c SHA256SUMS &&
  install -Dm755 flowspec-linux-amd64 "$HOME/.local/bin/flowspec"
```

### Opção 2 — Compilar o código-fonte

Com Git e Go 1.26.8, execute os comandos abaixo. O repositório já inclui a interface compilada. A primeira compilação pode precisar de acesso à rede para baixar os módulos Go.

```sh
git clone https://github.com/rodolfoalvesg/spec-flow.git
cd spec-flow
mkdir -p "$HOME/.local/bin"
CGO_ENABLED=0 go build -o "$HOME/.local/bin/flowspec" ./cmd/flowspec
```

### Verificar a instalação

```sh
export PATH="$HOME/.local/bin:$PATH"
flowspec --version
flowspec --help
```

Se o terminal não encontrar `flowspec` ao abrir outra sessão, inclua a linha `export PATH` no arquivo de inicialização do seu shell, como `~/.bashrc`. Para atualizar, encerre o servidor e repita a instalação. Para desinstalar, remova `~/.local/bin/flowspec`. O [histórico](#histórico-relatórios-e-replay) permanece no disco.

## Primeiro teste

Use o servidor do próprio FlowSpec como alvo. O exemplo verifica se a página inicial responde e se a API recusa uma consulta sem token. São duas leituras locais, sem credenciais ou serviços externos.

**1. No primeiro terminal**, inicie o servidor e deixe-o aberto. Se a porta 9090 estiver ocupada, use outra porta livre no comando e no campo `base_url` do próximo passo.

```sh
flowspec start --port 9090
```

**2. Em outro terminal**, crie os dois arquivos em uma pasta vazia. O perfil define **onde** executar. O manifesto define **o que** verificar.

```sh
mkdir -p ~/flowspec-demo
cd ~/flowspec-demo
cat > ambiente.yaml <<'YAML'
name: Demonstração
base_url: http://127.0.0.1:9090
allow_loopback: true
YAML

cat > teste.yaml <<'YAML'
version: '1.0'
name: Primeiro teste
scenarios:
  - id: pagina
    name: Abrir a interface
    request: {method: GET, path: /}
    assertions:
      - {type: status, value: 200}
  - id: acesso
    name: Exigir token na API
    request: {method: GET, path: /api/v1/health}
    assertions:
      - {type: status, value: 401}
YAML
```

**3. Valide, confira o plano e execute.** Apenas o último comando envia requisições ao alvo.

```sh
flowspec validate teste.yaml
flowspec plan teste.yaml --env ambiente.yaml
flowspec run teste.yaml --env ambiente.yaml
```

A saída esperada tem este formato, com um ID diferente a cada execução.

```text
PASSED     pagina
PASSED     acesso
Resultado PASSED • <ID da execução>
```

O segundo cenário passa porque o código esperado é `401`. Para experimentar uma falha, troque esse valor por `200`, execute novamente e compare os resultados com `flowspec history`. Restaure o valor antes de continuar. Encerre o servidor com Ctrl+C quando terminar.

## Interface web

Abra o link completo impresso por `flowspec start`. Ele contém o token da sessão no fragmento após `#`. Mantenha o link privado. A interface guarda o token na aba e remove o fragmento da barra de endereços.

1. Em **+ Ambiente**, importe `ambiente.yaml` ou cole o perfil do primeiro teste. Selecione o ambiente.
2. Importe `teste.yaml` ou cole o conteúdo do manifesto. Clique em **Gerar plano**.
3. Confira a origem HTTP, os métodos, a ordem, as dependências e as etapas de limpeza. A prévia de expansão é informativa.
4. Confirme as escritas quando solicitado e clique em **Executar plano**. Abra cada cenário para consultar status HTTP, duração e verificações.
5. Consulte o histórico para reabrir uma execução ou exportar JSON e JUnit.

A barra de progresso inclui a limpeza. Os contadores se referem aos cenários principais. **Cancelar execução** interrompe o trabalho em andamento e preserva a tentativa de limpeza. Fechar a aba mantém a execução ativa. O botão cancela apenas execuções iniciadas pela instância atual do servidor. Para a CLI, use Ctrl+C no terminal de origem.

Perfis importados e planos ficam em memória. Cada plano vale por 15 minutos e pode ser usado uma vez. Se mudar o ambiente ou o manifesto, gere outro plano. Perfis que autorizam segredos precisam ser carregados pelo terminal com `flowspec start --env caminho/do/perfil.yaml`.

## Piloto local

Para exercitar gravações, use a API de referência em [examples/pilot](examples/pilot). Você precisa do código-fonte e de Go para iniciar essa API. Execute os comandos na raiz do repositório, em uma sessão de terminal dedicada. A porta 8080 deve estar livre.

```sh
tmp=$(mktemp -d)
export XDG_STATE_HOME="$tmp/state"
export PILOT_TOKEN="$(cat /proc/sys/kernel/random/uuid)"
go build -o "$tmp/pilot" ./examples/pilot
"$tmp/pilot" &
pid=$!
```

Confirme que o processo iniciou em `127.0.0.1:8080` sem erro. No **mesmo terminal**, confira o destino e execute os três manifestos.

```sh
perfil=examples/pilot/local.yaml
flowspec plan examples/users.yaml --env "$perfil"
flowspec run examples/users.yaml --env "$perfil" --confirm-write
flowspec run examples/pilot/auth.yaml --env "$perfil"
flowspec run examples/pilot/payments.yaml --env "$perfil" --confirm-write
```

| Exemplo | O que verifica | Resultado esperado |
|---|---|---|
| [Usuários](examples/users.yaml) | Criação, duplicidade com 409, leitura, atualização e persistência | 5 cenários e 1 exclusão |
| [Autenticação](examples/pilot/auth.yaml) | Acesso anônimo recusado e identidade autenticada | 2 cenários |
| [Pagamentos simulados](examples/pilot/payments.yaml) | Valor zero, registro, repetição idempotente, conflito e valor original | 5 cenários e 1 exclusão |

Os dados da API ficam em memória. Os pagamentos usam centavos fictícios, sem contato com provedores financeiros. Para testar pela interface, execute `flowspec start --env "$perfil"` nesse terminal e importe um dos manifestos. Encerre a interface com Ctrl+C antes de continuar.

Enquanto o piloto estiver ativo, você pode testar o manifesto abaixo ou o [replay](#histórico-relatórios-e-replay). Ao terminar, encerre o processo que iniciou e feche a sessão dedicada para voltar ao histórico habitual.

```sh
kill "$pid"
unset PILOT_TOKEN
```

O histórico do piloto fica em `$tmp/state/flowspec`. O [guia do piloto](docs/08-piloto.md) também explica como verificar a detecção de falhas e coletar métricas com participantes.

## Gerando testes com inteligência artificial

Você pode usar um assistente de IA para preparar e revisar os testes e interpretar relatórios. O FlowSpec continua executando localmente, sem chamadas a modelos de IA. O envio de arquivos ao assistente é manual. Compartilhe apenas material autorizado, com dados sintéticos e sem tokens, cookies ou credenciais.

| Objetivo | Prompt para copiar | Material para anexar |
|---|---|---|
| Criar testes a partir de uma especificação | [Gerar manifesto](docs/prompts/gerar-manifesto.md) | OpenAPI, exemplos de requisições e respostas ou regras de negócio, URL de teste e operações permitidas |
| Verificar a cobertura e os riscos antes de executar | [Revisar manifesto](docs/prompts/revisar-manifesto.md) | Manifesto, perfil sem segredos, contrato e saída de `validate` ou `plan` |
| Investigar falhas e cenários bloqueados | [Analisar resultado](docs/prompts/analisar-resultado.md) | Relatório JSON ou JUnit e, se possível, os critérios de aceite |

### Exemplo com a autenticação do piloto

**1. Gere os arquivos.** Copie o bloco do primeiro prompt, anexe o [schema](schemas/manifest.schema.json) e preencha as entradas com o exemplo abaixo. A descrição da API pode ser substituída pela documentação do seu serviço.

```text
Contrato e objetivo
GET /me sem autenticação deve retornar 401.
GET /me com um token Bearer válido deve retornar 200 e o JSON {"role":"tester"}.
Verifique os dois comportamentos em cenários independentes.

URL base do ambiente autorizado
http://127.0.0.1:8080

Operações autorizadas
Somente GET /me. Nenhuma escrita ou limpeza.

Autenticação
Use a variável de processo PILOT_TOKEN somente no cenário autenticado.

Dados e ambiente
A API do piloto já está preparada. Ambiente descartável.
Autorize loopback e mantenha o acesso a redes privadas desativado.
```

**2. Revise e valide.** Salve os blocos YAML em `manifesto.yaml` e `ambiente.yaml`. Compare com o [manifesto de referência](examples/pilot/auth.yaml) e o [perfil do piloto](examples/pilot/local.yaml). Use o segundo prompt para revisar os arquivos. No terminal do [piloto ativo](#piloto-local), com `PILOT_TOKEN` definido, execute os comandos a seguir.

```sh
flowspec validate manifesto.yaml --env ambiente.yaml
flowspec plan manifesto.yaml --env ambiente.yaml
```

**3. Execute e analise.** Confira se o plano contém apenas dois `GET` no destino local previsto. Depois execute o comando abaixo e envie o arquivo revisado ao assistente junto com o terceiro prompt.

```sh
flowspec run manifesto.yaml --env ambiente.yaml --report json > resultado.json
```

O resultado esperado é de dois cenários `PASSED`. Se o acesso anônimo retornar `200`, confira se o perfil está enviando um header de autorização para todas as requisições. Preserve a expectativa de `401` até esclarecer a divergência.

## Manifesto YAML

Salve o exemplo abaixo como `cadastro.yaml`. Ele cria um usuário, captura o identificador devolvido, consulta o cadastro e remove o registro. Use o [perfil local](examples/local.yaml) com o piloto em execução na porta 8080.

```yaml
version: '1.0'
name: Cadastro de usuário
variables:
  email: '${gen.email}'
requirements:
  - id: R1
    description: O cadastro deve preservar o e-mail informado
scenarios:
  - id: criar
    name: Criar usuário
    request:
      method: POST
      path: /users
      timeout_ms: 5000
      headers: {Content-Type: application/json}
      body: {name: Ana, email: '${vars.email}'}
    assertions:
      - {type: status, value: 201}
      - {type: exists, pointer: /id}
    capture: {usuario: /id}
  - id: consultar
    name: Conferir cadastro
    depends_on: [criar]
    requirements: [R1]
    request: {method: GET, path: '/users/${vars.usuario}'}
    assertions:
      - {type: status, value: 200}
      - {type: header_equals, header: Content-Type, value: application/json}
      - {type: equals, pointer: /email, value: '${vars.email}'}
      - {type: cel, expression: 'response.body.name == "Ana"'}
cleanup:
  - id: excluir
    name: Remover usuário criado
    request: {method: DELETE, path: '/users/${vars.usuario}'}
    assertions:
      - {type: status, value: 204}
```

```sh
flowspec validate cadastro.yaml
flowspec plan cadastro.yaml --env examples/local.yaml
flowspec run cadastro.yaml --env examples/local.yaml --confirm-write
```

### Estrutura e ordem de execução

| Campo | Uso |
|---|---|
| `version`, `name`, `scenarios` | Obrigatórios. Escreva a versão como string `'1.0'` e dê a cada cenário um ID único. |
| `variables` | Valores JSON, referências e geradores resolvidos por execução. |
| `requirements` | Critérios identificados por ID. Os cenários indicam os critérios que verificam. |
| `request` | Método, caminho relativo iniciado por `/` e, opcionalmente, headers, corpo JSON e `timeout_ms`. |
| `assertions` | Verificações sobre a resposta. Veja as cinco formas no exemplo acima. |
| `depends_on` | IDs que precisam passar antes do cenário atual. Ciclos são rejeitados. |
| `capture` | Mapa de nomes únicos para caminhos JSON Pointer no corpo da resposta. |
| `cleanup` | Etapas finais em ordem declarada, sem `depends_on`. |
| `expansion` | Regras opcionais para prever casos de fronteira. |

Os métodos aceitos são `GET`, `HEAD`, `OPTIONS`, `POST`, `PUT`, `PATCH` e `DELETE`. Use caminho relativo, como `/users?limit=10`. O destino vem do perfil. O parser rejeita campos desconhecidos, chaves duplicadas, aliases, tags personalizadas e múltiplos documentos. Consulte o [schema executável](schemas/manifest.schema.json) e a [especificação do manifesto](docs/03-manifesto.md).

O planejador respeita as dependências e usa a ordem de declaração para desempatar. Uma captura fica disponível após todas as verificações e extrações do cenário passarem. Quem a consome precisa depender do produtor direta ou indiretamente. Uma falha bloqueia os dependentes e permite que os casos independentes continuem.

### Variáveis e verificações

- `${gen.email}` e `${gen.uuid}` geram um valor por variável declarada em cada execução. Reutilize o resultado com `${vars.email}` ou outro nome declarado.
- `${vars.usuario}` usa a captura do exemplo. Um template que ocupa todo o valor JSON preserva o tipo. A interpolação em texto exige um escalar. Valores interpolados no caminho ou na query são codificados para URL.
- `status` exige o código HTTP exato. `header_equals` compara o valor do header e ignora maiúsculas e minúsculas no nome do header.
- `exists` aceita um campo presente com valor `null`. `equals` compara a estrutura JSON e distingue o número `42` da string `"42"`. Em JSON Pointer, `/items/0/id` acessa o ID do primeiro item.
- `cel` avalia uma expressão booleana com `request`, `response` e `vars`. A compilação acontece antes das chamadas. Uma expressão falsa gera `FAILED` e um erro de avaliação gera `ERROR`. Limites de 4.096 caracteres e 10.000 unidades de custo.

### Expansão de cenários

O [manifesto de usuários](examples/users.yaml) inclui estas regras no nível raiz.

```yaml
expansion:
  - {scenario_id: create, pointer: /name, kind: required, expected_status: 400}
  - {scenario_id: create, pointer: /name, kind: min_length, limit: 3, expected_status: 400}
```

```sh
flowspec plan examples/users.yaml --env examples/local.yaml --expand
```

A primeira regra remove o nome e a segunda envia dois caracteres. Também existem `max_length`, `minimum` e `maximum`. Cada caso altera um campo, verifica o status informado e não publica capturas. **A CLI e a interface oferecem apenas a prévia da expansão.** Para executar casos gerados pela API Go, use `runner.RunExpanded` com `Enabled`, `Disposable` e um adaptador `ExecuteIsolated` que crie e descarte uma fixture independente por caso.

## Ambientes e segredos

Use um perfil por destino. O perfil abaixo autoriza uma variável de processo, adiciona um header padrão e oculta um campo do manifesto salvo no histórico. Substitua o endereço pelo da sua API de teste.

```yaml
name: Homologação
base_url: https://api.example.com
headers:
  Authorization: 'Bearer ${env.API_TOKEN}'
allowed_secrets: [API_TOKEN]
allow_loopback: false
allow_private: false
disposable: false
redact_pointers:
  - /scenarios/0/request/body/customer/email
```

Salve como `homologacao.yaml`. Em Bash, leia o token sem digitá-lo no histórico do shell. O exemplo prepara o plano sem chamar a API.

```bash
read -rsp 'Token de homologação: ' API_TOKEN
echo
export API_TOKEN
flowspec plan examples/users.yaml --env homologacao.yaml
unset API_TOKEN
```

- `allowed_secrets` autoriza por nome as variáveis de processo usadas por `${env.NOME}`. Defina os valores antes de iniciar a CLI ou o servidor. Evite gravar credenciais no YAML.
- Os headers do cenário sobrescrevem os do perfil sem distinção de caixa. Para testar acesso anônimo e autenticado no mesmo fluxo, envie o header apenas no cenário autenticado, como em [auth.yaml](examples/pilot/auth.yaml).
- `allow_loopback` autoriza a própria máquina. `allow_private` autoriza redes privadas. Ambos começam desativados. Habilite apenas o acesso necessário.
- `disposable` indica que o ambiente é descartável. A opção não cria isolamento nem remove recursos automaticamente.
- `redact_pointers` usa JSON Pointer a partir da raiz do manifesto, com índices a partir de zero. A ocultação vale para novas cópias salvas no histórico. A requisição utiliza os dados originais e os registros antigos permanecem inalterados.

## Linha de comando

Use `flowspec COMANDO --help` para consultar as opções de cada comando. Substitua `ARQUIVO`, `PERFIL` e `RUN_ID` pelos caminhos e pelo identificador reais.

| Comando | Finalidade e opções |
|---|---|
| `flowspec validate ARQUIVO` | Valida schema, referências, dependências, expansão e CEL. Inclua `--env PERFIL` quando precisar resolver segredos. |
| `flowspec plan ARQUIVO --env PERFIL` | Exibe destino, ordem, métodos, dependências e orçamento de requisições. Aceita `--expand`. |
| `flowspec run ARQUIVO --env PERFIL` | Executa o plano. `POST`, `PUT`, `PATCH` e `DELETE` exigem `--confirm-write`, inclusive na limpeza. |
| `flowspec start` | Abre o servidor em `127.0.0.1:9090`. Aceita `--port` e `--env`. |
| `flowspec history` | Lista execuções. Aceita `--report json` e `--prune`. |
| `flowspec report RUN_ID` | Exporta o resultado armazenado com `--format json` ou `--format junit`. |
| `flowspec replay RUN_ID` | Inicia nova execução. Aceita `--env`, `--confirm-write`, `--exact-inputs` e `--report`. |

`validate` e `plan` aceitam `--report text` ou `--report json`. Nenhum dos dois cria o banco ou envia requisições ao destino. `run` e `replay` também aceitam `--report junit`. O relatório vai para a saída padrão e os diagnósticos para a saída de erro.

### Automação e códigos de saída

Com o piloto ativo, este exemplo gera um arquivo JUnit e preserva o código da execução para o pipeline. Use-o em um script ou etapa de CI, pois `exit` encerra o shell atual.

```sh
codigo=0
flowspec run examples/users.yaml --env examples/local.yaml --confirm-write --report junit > resultado.xml || codigo=$?
exit "$codigo"
```

| Código | Significado |
|---|---|
| `0` | Comando concluído com sucesso |
| `1` | Pelo menos uma verificação falhou |
| `2` | Configuração inválida ou confirmação ausente |
| `3` | Erro técnico ou falha de limpeza |
| `130` | Execução cancelada |

Um cenário pode passar (`PASSED`), divergir da expectativa (`FAILED`), encontrar erro técnico (`ERROR`), ser bloqueado por uma dependência (`BLOCKED`) ou ser cancelado (`CANCELLED`). A limpeza segue a ordem declarada e tem 30 segundos próprios, inclusive após cancelamento. Uma captura indisponível gera `SKIPPED` na limpeza. Uma falha de limpeza eleva o resultado global para `ERROR`.

## Histórico, relatórios e replay

O SQLite fica em `$XDG_STATE_HOME/flowspec/history.db` ou, por padrão, `~/.local/state/flowspec/history.db`. A CLI e a interface compartilham o banco e o bloqueio de execução quando usam o mesmo diretório de estado.

```sh
flowspec history
flowspec history --report json
```

Copie o ID de uma execução concluída e substitua `RUN_ID` nos comandos seguintes.

```sh
flowspec report RUN_ID --format json > resultado.json
flowspec report RUN_ID --format junit > resultado.xml
```

O JSON inclui plano, dependências, duração, status HTTP, verificações e limpeza. Quando há falhas, `failures` reúne informações para investigar a cadeia de dependências. O JUnit inclui a limpeza na suíte e representa bloqueios como testes ignorados. `report` lê o banco e retorna zero se conseguiu exportar, mesmo quando o teste original falhou.

### Reexecutar

Para repetir o CRUD do piloto, mantenha a API ativa e use o ID da execução de usuários.

```sh
flowspec replay RUN_ID --env examples/local.yaml --confirm-write
flowspec replay RUN_ID --env examples/local.yaml --confirm-write --exact-inputs
```

O replay recompila a cópia salva e cria uma execução com novo ID e vínculo `parent_run_id`. Por padrão, a seed e os dados gerados mudam. Em ambiente descartável, `--exact-inputs` repete os valores dos geradores. As respostas, capturas, credenciais e estado externo podem mudar. O perfil é opcional apenas quando o histórico contém uma origem reutilizável. Se houver valores removidos da cópia, execute `run` com o arquivo original.

### Retenção

A listagem mostra data UTC, ID, estado e código de erro. Após cada execução, a retenção remove registros concluídos com mais de 30 dias ou fora dos 1.000 mais recentes. **`flowspec history --prune` aplica a remoção imediatamente.** Execuções ativas são preservadas. Exporte os resultados que deseja guardar antes de aplicar a limpeza.

## API local

O servidor de `flowspec start` expõe as rotas abaixo em `http://127.0.0.1:9090/api/v1`. Use a porta escolhida em `--port`. Todas as rotas exigem o header `X-FlowSpec-Token` com o trecho do link após `#`. Operações de escrita exigem `Origin` igual à origem do servidor. Para enviar JSON, inclua `Content-Type: application/json`.

Exemplo em Bash com curl. Cole apenas o token quando solicitado.

```bash
base=http://127.0.0.1:9090
read -rsp 'Token da sessão: ' token
echo
curl -fsS -H "X-FlowSpec-Token: $token" "$base/api/v1/health"
unset token
```

| Método e rota relativa | Finalidade |
|---|---|
| `GET /health` | Consultar versão e estado do servidor. |
| `POST /manifests` | Importar `{"yaml":"..."}` e obter `id` e `hash`. |
| `GET /manifests/{id}` | Consultar a cópia filtrada do manifesto. |
| `GET /environments` | Listar os perfis disponíveis na sessão. |
| `POST /environments` | Importar `{"yaml":"..."}` sem autorizar segredos do processo. |
| `POST /plans` | Enviar `manifest_id` e `environment_id`. Retorna `plan_id`, validade, plano e prévia da expansão. |
| `POST /runs` | Enviar `plan_id` e `confirm_write`. HTTP 202 devolve `run_id`. |
| `GET /runs` | Consultar o histórico com paginação por `limit` e `cursor`. |
| `GET /runs/{id}` | Consultar estado, contadores e disponibilidade de cancelamento. |
| `GET /runs/{id}/events` | Receber eventos SSE. Use o header `Last-Event-ID` para retomar após uma desconexão. |
| `POST /runs/{id}/cancel` | Solicitar cancelamento. HTTP 202 confirma o pedido. Aguarde `run.finished` para o resultado final. |
| `GET /runs/{id}/report` | Exportar com `?format=json` ou `?format=junit`. |

O fluxo de eventos envia um comentário de manutenção a cada 15 segundos. HTTP 204 indica que o cursor já alcançou o final de uma execução encerrada. O servidor gera outro token a cada inicialização.

## Segurança e limites

Use ambientes de teste autorizados e dados sintéticos. Antes de confirmar uma escrita, revise o destino e o que será removido. Uma limpeza pode falhar se o serviço ficar indisponível.

- **Rede.** O executor valida os endereços resolvidos e fixa o IP selecionado. As chamadas não seguem redirecionamentos automaticamente, não usam o proxy do ambiente e não compartilham cookies.
- **Tempo.** O timeout por requisição é de 5 segundos por padrão e pode chegar a 60 segundos. A limpeza tem prazo próprio de 30 segundos.
- **Tamanho.** O manifesto e o perfil aceitam até 1 MiB cada. O corpo da resposta descomprimido tem limite de 1 MiB. São aceitas respostas sem compressão ou com gzip. O limite de cabeçalhos HTTP é de 64 KiB.
- **Execução.** São permitidas até 500 etapas incluindo a limpeza, 1 MiB por orçamento de substituições e 8 MiB de capturas acumuladas.
- **Dados locais.** O histórico inclui uma cópia filtrada do manifesto, hashes, seed, resumo do plano, origem HTTP, eventos e resultados. Dados literais do manifesto podem permanecer. Credenciais conhecidas, campos sensíveis e parâmetros de consulta são ocultados na cópia. Configure `redact_pointers` para outros campos.
- **Relatórios.** O JSON e o JUnit omitem corpos de resposta, valores capturados e headers resolvidos. Revise nomes e identificadores antes de compartilhar resultados.

## Problemas comuns

| Sintoma | Como resolver |
|---|---|
| `flowspec: command not found` | Confira `"$HOME/.local/bin/flowspec" --version` e ajuste o `PATH` no terminal atual. |
| `address already in use` | Use `flowspec start --port 9091` e abra o novo link. No primeiro teste, mude também o `base_url` para `http://127.0.0.1:9091`. |
| Conexão recusada no piloto | Confira se a API de referência iniciou em 8080. A porta 9090 pertence à interface do FlowSpec. |
| Destino local bloqueado | Confira o endereço e habilite `allow_loopback: true` no perfil local autorizado. |
| Segredo ausente | Confira o nome em `allowed_secrets` e exporte a variável no terminal que inicia o processo. Reinicie a interface com `--env`. |
| Escrita recusada | Inspecione `plan`, incluindo a limpeza. Depois de revisar, use `--confirm-write`. |
| Plano expirado ou já utilizado | Gere outro plano na sessão atual. |
| API local retorna 401 ou 403 | Confira o token da sessão, o host, a porta e o header `Origin`. Use o link da instância atual. |
| Execução bloqueada | Verifique se há uma execução ativa na CLI ou na interface. Aguarde a conclusão ou cancele na origem. |
| Replay recusado | Forneça o perfil correto. Se a cópia tiver campos ocultados, use `run` com o manifesto original. |

## Desenvolvimento

### Organização do repositório

| Caminho | Responsabilidade |
|---|---|
| [cmd/flowspec](cmd/flowspec) e [internal/cli](internal/cli) | Entrada do programa e comandos do terminal. |
| [internal/app](internal/app) | Preparação, planejamento e persistência compartilhados pela CLI e pelo servidor. |
| [internal/manifest](internal/manifest), [schemas](schemas) e [internal/environment](internal/environment) | Leitura do manifesto, validação e perfis de destino. |
| [internal/planner](internal/planner), [internal/variable](internal/variable) e [internal/patterns](internal/patterns) | Ordem de execução, resolução de valores e regras de expansão. |
| [internal/runner](internal/runner), [internal/engine](internal/engine) e [internal/executor/http](internal/executor/http) | Coordenação da execução, etapas e transporte HTTP. |
| [internal/assertion](internal/assertion) e [internal/security](internal/security) | Avaliação das respostas e proteção de dados sensíveis. |
| [internal/storage/sqlite](internal/storage/sqlite) e [internal/report](internal/report) | Histórico, eventos e exportação. |
| [internal/server](internal/server) e [web](web) | API local e interface React incorporada. |

### Testes

Execute na raiz do projeto. Os testes de integração usam servidores temporários em loopback. A detecção de corrida em Linux requer CGO e um compilador C.

```sh
go test ./...
go test -race ./...
go vet ./...
go test -v ./examples/pilot
go test -v ./internal/engine -run 'TestUsersCRUD|TestUsersExpansion'
```

### Atualizar a interface

Use Node.js 22.16.0 e npm após alterar `web/src`. O código compilado em `web/dist` acompanha o repositório. Recompile o executável para incorporar os novos arquivos.

```sh
(cd web && npm ci && npm run build)
go build -o /tmp/flowspec ./cmd/flowspec
/tmp/flowspec start
```

### Gerar e verificar a distribuição

Em Linux amd64, use Go 1.26.8, Node.js 22.16.0 com npm, Python 3 e curl. Deixe a porta 19431 livre.

```sh
./scripts/build.sh
./scripts/check-release.sh
```

A pasta `dist/` contém `flowspec-linux-amd64`, `SHA256SUMS` e o inventário CycloneDX `flowspec.cdx.json` com módulos Go e dependências de produção da interface. O teste instala o binário em um diretório temporário, valida o manifesto de usuários e confere os arquivos da interface. O [workflow de distribuição](.github/workflows/distribution.yml) compara dois builds, executa os testes e publica o artefato da execução.

## Documentação complementar

Os documentos de projeto incluem propostas e metas. Para verificar o comportamento da versão instalada, consulte também `flowspec --version` e `flowspec COMANDO --help`.

- [Produto e critérios de aceite](docs/01-produto.md)
- [Arquitetura e decisões técnicas](docs/02-arquitetura.md)
- [Manifesto v1](docs/03-manifesto.md)
- [Motor de execução](docs/04-motor.md)
- [Plataforma e interface](docs/05-plataforma.md)
- [Segurança](docs/06-seguranca.md)
- [Roadmap e métricas](docs/07-roadmap.md)
- [Piloto local e roteiro de validação](docs/08-piloto.md)
