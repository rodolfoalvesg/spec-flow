# 05 — Persistência, API, CLI e UX

## SQLite
DDL inicial em schemas/storage.sql. Ativar foreign_keys por conexão, WAL e busy_timeout. Migrações numeradas e transacionais; backup antes de migração incompatível. Um escritor coordenado, leitura concorrente. Manifestos e planos imutáveis; ambiente registrado como snapshot sanitizado. Segredos jamais gravados. Retenção padrão 30 dias, limite de 1000 runs; limpeza manual e automática, sem remover execução ativa. Arquivos locais com permissões restritas. Ao reiniciar, runs RUNNING tornam-se ERROR/INTERRUPTED; não retomar escrita automaticamente.

## API local v1
| Método e rota | Contrato |
|---|---|
| GET /api/v1/health | 200 versão e estado |
| POST /api/v1/manifests | 201 id/hash; 422 diagnóstico de schema |
| GET /api/v1/manifests/{id} | 200 snapshot |
| GET /api/v1/environments | 200 lista sanitizada |
| POST /api/v1/environments | 201 perfil validado |
| POST /api/v1/plans | 200 plano; body manifest_id, environment_id |
| POST /api/v1/runs | 202 run_id; body plan_id, confirm_write |
| GET /api/v1/runs | 200 paginação cursor, limit máximo 100 |
| GET /api/v1/runs/{id} | 200 estado, contadores, resultados |
| GET /api/v1/runs/{id}/events | SSE com id sequencial e Last-Event-ID |
| POST /api/v1/runs/{id}/cancel | 202 cancelamento solicitado |
| GET /api/v1/runs/{id}/report?format=json | 200 relatório JSON; junit alternativo |
| POST /api/v1/runs/{id}/replay | 202 nova execução, confirmação de escrita |

Planos ficam em memória até iniciar run, expiram em 15 min; execução persiste snapshot. Erros application/problem+json com type, title, status, detail, code, errors (pointer/message). 404 inexistente; 409 estado incompatível; 413 tamanho; 422 inválido; 429 limite de runs; 500 erro interno sanitizado. Uma execução ativa no MVP. SSE: run.started, scenario.started, scenario.finished, run.finished; heartbeat 15 s, reconexão pelo cursor persistido. Eventos não carregam credenciais.

## CLI
```
flowspec validate examples/users.yaml
flowspec plan examples/users.yaml --env examples/local.yaml
flowspec run examples/users.yaml --env examples/local.yaml --confirm-write --report json
flowspec replay RUN_ID --confirm-write
flowspec start --port 9090
```
Exit codes: 0 aprovado/validação válida; 1 assertions falharam; 2 configuração inválida; 3 erro técnico; 130 cancelamento. JSON em stdout quando solicitado; logs stderr. CLI e UI compartilham o core; lock local impede duas instâncias escrevendo/rodando simultaneamente no MVP.

## Interface
Tela inicial: projetos/manifestos recentes, ambiente selecionado, histórico. Editor YAML com diagnósticos por linha; importar arquivo ou colar texto. Preview: métodos, destinos, dependências, casos gerados, orçamento e aviso de escrita. Execução: contadores PASSED/FAILED/ERROR/BLOCKED, progresso SSE, cancelar. Detalhe: request/response sanitizados, assertion esperada/observada, origem do caso, dependências, duração. Histórico: filtros, exportação, replay. Não usar cores como único indicador; teclado e contraste acessíveis. Não simular resultados como se fossem reais.
