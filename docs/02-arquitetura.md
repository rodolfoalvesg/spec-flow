# 02 — Arquitetura e ADRs

## Contexto e componentes
```mermaid
flowchart TD
  IDE[IDE / agente externo] --> M[Manifesto]
  M --> C[CLI ou Web local]
  C --> P[Compiler: parse, validate, expand, plan]
  P --> E[Engine: scheduler e contexto]
  E --> H[HTTP executor]
  H --> T[API alvo]
  E --> A[Assertions e captura]
  E --> R[Eventos e relatório]
  R --> S[(SQLite)]
  R --> C
```
O processo local contém servidor Echo, frontend React compilado com go:embed, CLI Cobra e composição Uber FX na borda. Core sem dependência de Echo, FX, SQLite ou UI. O runner não usa LLM, embeddings ou serviços externos de inferência.

## Estrutura
```
cmd/flowspec/
internal/{manifest,compiler,planner,patterns,engine,assertion,variable,report}/
internal/executor/http/
internal/storage/sqlite/
internal/{environment,security,server,cli}/
web/
schemas/
examples/
testdata/
```
Dependências apontam para contratos do core; adapters implementam portas. Tipos de domínio não carregam DTOs HTTP ou modelos SQL. Composição em cmd. Context propagado a I/O; relógio e gerador injetáveis para testes.

## Contratos Go (propostos)
```go
type Compiler interface {
    Compile(ctx context.Context, m Manifest, opts CompileOptions) (Plan, error)
}
type Executor interface {
    Execute(ctx context.Context, req ResolvedRequest) (Observation, error)
}
type Evaluator interface {
    Evaluate(ctx context.Context, rules []Assertion, obs Observation, vars Variables) ([]AssertionResult, error)
}
type Runner interface {
    Run(ctx context.Context, plan Plan, env Environment, sink EventSink) (RunResult, error)
}
type EventSink interface {
    Publish(ctx context.Context, event Event) error
}
type RunStore interface {
    Create(ctx context.Context, run RunRecord) error
    Append(ctx context.Context, event Event) error
    Finish(ctx context.Context, result RunResult) error
}
```
Tipos acima são contratos de design, não código compilável. Plan contém nós imutáveis, arestas, ordem estável e orçamento; Observation contém status, headers, corpo limitado e duração; erros tipados distinguem configuração, transporte, avaliação e persistência. EventSink recebe eventos ordenados pelo coordenador.

## ADRs
| ADR | Decisão | Alternativa / consequência |
|---|---|---|
| 001 | Local-first, monólito modular | SaaS adiado; sem custo fixo de hospedagem |
| 002 | Go + net/http | Motor externo Hurl/Step CI pode acelerar, mas limita controle do plano; reavaliar após spike |
| 003 | SQLite com driver pure Go a selecionar | PostgreSQL só em versão compartilhada; um escritor coordenado |
| 004 | React embarcado | UI desktop nativa adiada; navegador local |
| 005 | YAML/JSON + JSON Schema 2020-12 | DSL própria complexa evitada |
| 006 | JSON Pointer RFC 6901 + CEL-Go | JSONPath adiado para reduzir ambiguidades; mudança em relação à proposta inicial |
| 007 | Sem retry HTTP automático | Evita duplicidade de escrita; polling explícito futuro |
| 008 | Sem IA runtime | Geração baseada em regras e contratos, sem interpretação de linguagem natural |
| 009 | Segredos por variável de ambiente | Cofre e keychain futuros; não persistir valores |

## Distribuição
Build frontend → copiar dist para diretório embed → go build. Fixar versões em go.mod e lockfile npm; build reproduzível em CI, checksums e SBOM. `flowspec start` escuta 127.0.0.1:9090; se porta ocupada, erro e opção --port. Dados em diretório de configuração do SO (XDG no Linux). Não exigir Docker para uso; Docker opcional para APIs de referência.

## ADR provisório — Parser do manifesto v1
O pacote `internal/manifest` usa go.yaml.in/yaml/v3 para inspecionar a árvore antes de construir mapas. O validador santhosh-tekuri/jsonschema/v6 compila uma vez o schema incorporado ao binário. O padrão de path usa sintaxe compatível com Go e rejeita fragmentos e URLs iniciadas por duas barras.

O parser lê até 1 MiB mais um byte para detectar excesso. Por precaução, limita a profundidade a 128 níveis e aceita números na sintaxe JSON com até quatro dígitos no expoente. Use aspas para datas e outros escalares que devem permanecer strings. IDs de requisitos, cenários e limpeza compartilham um espaço de nomes. A validação das referências, do grafo e dos templates fica no compilador.

## ADR provisório — Expansão no M3.1

O plano de expansão mantém a regra separada do corpo para evitar armazenar valores resolvidos de segredos. A validação ocorre antes da execução. O identificador gerado combina um hash do ID base e o índice da regra (a partir de zero). O limite de 500 inclui casos gerados e cleanup. O executor isolado recebe o ID do caso e a requisição alterada. O adaptador do ambiente é responsável pelo provisionamento e descarte da fixture, inclusive se a API aceitar uma entrada inválida. A ausência desse adaptador impede a execução expandida.

## ADR 010 — SQLite local e recuperação

O adaptador `internal/storage/sqlite` usa `modernc.org/sqlite` com `database/sql` para manter a compilação Linux sem CGO. A migração 1 incorpora `schemas/storage.sql`. A migração 2 protege snapshots e resultados com triggers. O banco registra a versão em `PRAGMA user_version`. A atualização ocorre em transação e rejeita versões futuras. As duas migrações iniciais são aditivas. Uma migração incompatível futura exige backup prévio.

WAL permite leituras durante a execução. Cada conexão ativa foreign keys e busy timeout de 5 segundos. Transações de escrita usam BEGIN IMMEDIATE. O bloqueio do processo acompanha o diretório de estado do banco. A recuperação exige o bloqueio exclusivo para evitar interromper uma execução legítima.

O runner recebe um callback para registrar cada etapa. Cenário, assertions e evento final são gravados na mesma transação. Em falha de persistência, o motor interrompe novos cenários, tenta cleanup e sinaliza erro técnico. Apenas o adaptador conhece SQL. O hash do plano inclui o SHA-256 do manifesto original e a previsão serializada. Os snapshots sanitizados podem perder valores literais sensíveis e não garantem reprodução exata.

## ADR 011 — API e interface local no M5.1

O pacote `internal/app` reúne preparação, planejamento, bloqueio e persistência para a CLI e o servidor Echo. O navegador recebe uma interface React incorporada via `go:embed`. O servidor emite um token aleatório por inicialização e o link de entrada usa o fragmento para que o token fique fora da requisição HTTP inicial. A API exige `X-FlowSpec-Token`, Host local e Origin da própria interface em operações mutáveis. A autorização de variáveis de processo permanece no terminal.

O catálogo da sessão guarda até 32 manifestos recentes e 32 perfis. Cada importação recebe JSON com o campo `yaml`. O servidor aceita até 32 planos simultâneos, com expiração de 15 minutos. O início de uma execução exige o bloqueio compartilhado com a CLI e grava o ID no SQLite antes da resposta 202. O M5.1 usa consultas periódicas de status. Eventos SSE e cancelamento individual ficam para o M5.2.

## ADR 012 — Eventos de execução no M5.2

O SQLite é a fonte de eventos ordenados por execução. O servidor assina notificações de commit antes de ler cada lote para evitar perder eventos entre a leitura e a espera. Uma consulta por segundo também detecta commits da CLI, que roda em outro processo. O cliente usa a API Fetch para enviar o token no cabeçalho e retomar com o último ID recebido. Os eventos contêm identificadores, estados, duração e status HTTP. O relatório consolidado fornece os detalhes das assertions.

A requisição de início e a transmissão SSE têm ciclos de vida independentes da execução. O servidor guarda o cancelamento do contexto associado ao ID ativo. Somente essa instância pode interromper a execução. O motor mantém a limpeza em contexto separado.

## ADR 013 — Proteção de snapshots por execução no M6.1

Dois perfis podem aplicar regras diferentes ao mesmo manifesto. O perfil aceita uma lista opcional de caminhos JSON Pointer em `redact_pointers`. A aplicação oculta os campos indicados ao gerar a cópia para o histórico. A consulta do manifesto na API combina as regras dos perfis carregados na sessão.

A migração 3 preserva o conteúdo existente em `manifests`. Quando a cópia protegida difere da primeira versão armazenada para o mesmo hash, o SQLite grava essa cópia em `runs.manifest_snapshot`. O replay prefere a versão da execução e usa a cópia compartilhada quando a coluna está vazia. A migração preserva os registros históricos sem aplicar novas regras retroativamente.
