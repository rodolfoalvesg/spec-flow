# 06 — Segurança, testes e operação

## Modelo de ameaças
Manifestos são entrada não confiável; APIs podem retornar conteúdo malicioso. Servidor local não é automaticamente seguro: sites externos podem tentar CSRF ou DNS rebinding. Bind loopback, validar Host e Origin, CORS fechado, token de sessão aleatório entregue à UI local, CSRF em operações mutáveis; cookies SameSite=Strict quando usados. Nunca expor servidor em 0.0.0.0 no MVP. Escapar conteúdo de respostas na UI, CSP restritiva, sem HTML arbitrário.

## Rede e efeitos
Ambiente escolhido pelo usuário é única autoridade de destino. URL HTTP/HTTPS, sem userinfo; validar host/porta e resolução DNS, fixar IP autorizado no dial mantendo TLS/SNI correto; bloquear destinos de metadados cloud e redirecionamentos. Loopback permitido explicitamente; redes privadas somente quando autorizadas no perfil. Sem acesso file:// ou comandos shell. Confirmar POST/PUT/PATCH/DELETE e expansão antes de rodar. Produção fora do escopo; não confiar só no nome do ambiente. Limitar concorrência, tempo, tamanho e total de requests. Cleanup não é rollback; falha pode deixar resíduos.

## Segredos e privacidade
Referências env somente allowlist. Redigir Authorization, Cookie, Set-Cookie, API keys e valores secretos conhecidos; permitir JSON Pointers adicionais de redação. Corpos de request/response não persistidos por padrão; opt-in para evidência sanitizada. Dados pessoais de teste sintéticos. Relatórios e logs não incluem valores de captura sensíveis; erros também passam por redação. Não prometer detecção perfeita de segredos desconhecidos. Nenhuma telemetria externa. Arquivos com acesso restrito ao usuário.

## Estratégia de testes
| Camada | Casos mínimos |
|---|---|
| Parser | YAML duplicado, versão inválida, aliases, tamanho, campo desconhecido |
| Planner | ciclo, dependência inexistente, captura sem dependência, ordem estável |
| Assertions | status 409 esperado, null vs ausente, números, JSON inválido, CEL não booleano |
| HTTP | timeout, cancelamento, TLS inválido, redirect, resposta grande, DNS bloqueado |
| Engine | falha independente, bloqueio transitivo, cleanup, cancelamento, seed |
| Expansion | limites, ausência de campo, teto de casos, não inferir status |
| SQLite | migração, crash, retenção, rollback, foreign keys |
| UI/API | CSRF, Host inválido, XSS, reconexão SSE, exportação sanitizada |
| E2E | CRUD real com httptest e API de referência; falha intencional detectada |

Go: go test ./..., go test -race ./..., go vet ./..., fuzz parser e templates. Frontend: testes unitários e E2E local. Meta inicial 80% cobertura de branches críticos onde mensurável; não substituir testes comportamentais por percentual. CI sem chamadas externas de IA. Benchmark 500 cenários com servidor local e latência controlada; medir overhead separado da latência alvo.

## Operação
Logs estruturados locais com run_id, scenario_id e error_code; sem payload por padrão. Diagnóstico de porta ocupada, banco bloqueado, certificado e rede. Backup/exportação explícitos; desinstalação informa diretório de dados. Dependências com versões fixadas, análise de vulnerabilidades e licenças antes de distribuir.
