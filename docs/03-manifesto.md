# 03 — RFC: manifesto v1

Status: proposta normativa para o MVP. Schema executável em schemas/manifest.schema.json. YAML é convertido em JSON sem coerções implícitas além dos tipos YAML básicos. Rejeitar chaves duplicadas, aliases, tags customizadas, documentos múltiplos e campos desconhecidos. Versão literal "1.0". IDs únicos, case-sensitive, ASCII, máximo 64 caracteres.

## Estrutura
- version, name, scenarios obrigatórios; variables, requirements, expansion, cleanup opcionais.
- variables: valores JSON estáticos ou strings com templates. Geradores: `${gen.uuid}` e `${gen.email}` apenas em variáveis declaradas, resolvidos uma vez por execução por variável. Seed registra geração pseudoaleatória; run ID separa execuções normais.
- scenarios: id, name, request, assertions; depends_on, capture, requirements opcionais.
- request: method, path relativo iniciado por /, headers, body JSON, timeout_ms. Sem URL absoluta ou fragmento; query pode integrar path. Headers do cenário sobrescrevem ambiente sem distinção de caixa.
- assertions: status, equals, exists, cel. equals e exists usam JSON Pointer sobre body; header_equals usa nome de header case-insensitive. `exists` aceita null como existente. Status é inteiro exato. Comparação JSON estrutural, sem coerção string/número; números decimais comparados sem perda de precisão. CEL usa números representáveis e falha explicitamente em overflow/conversão inválida.
- capture: mapa de nome para JSON Pointer. Capturas só publicadas se todas as assertions passarem e todas as extrações forem válidas. Nomes globais únicos; referências a capturas exigem dependência transitiva.
- requirements: IDs de critérios independentes, vinculados pelos cenários. Cobertura indica vínculo e resultado, não suficiência semântica.
- cleanup: mesmos contratos de cenário, executados ao final em ordem declarada; dependências não permitidas. Se variável necessária não existir, SKIPPED com motivo; falhas de limpeza são registradas separadamente.

## Templates
`${vars.email}` e `${vars.user_id}` referenciam contexto da execução. `${env.API_TOKEN}` é referência a variável de processo autorizada no perfil de ambiente; não é permitido ler variáveis arbitrárias. Templates ocupando todo valor JSON preservam tipo; interpolação parcial exige escalar. No path, valores são codificados como segmentos URL; para query, usar valores codificados no contexto de query. Sem avaliação recursiva de valores vindos da API. Variável ausente é erro de configuração/execução, nunca string vazia silenciosa.

## CEL
Contexto: request (method, path, body, headers), response (status, body, headers, duration_ms), vars (mapa). Sem I/O, relógio ou funções arbitrárias. Expressão compilada antes da execução; resultado deve ser bool; false = FAILED, erro de avaliação = ERROR. Limitar custo e tamanho da expressão. Segredos não entram no contexto CEL. JSON inválido em resposta com assertion de corpo resulta ERROR.

## Expansão
`expansion` lista regras vinculadas a um cenário base independente de capturas. Cada regra declara pointer, kind, expected_status e limite quando necessário. O motor gera clones com alteração única e IDs estáveis; substitui assertions por status esperado, não copia capturas. Campos obrigatórios: remoção; min_length: comprimento limite-1; max_length: limite+1; minimum: valor-1; maximum: valor+1 (inteiros). Não inferir status 400/422 a partir de schema. Cenários gerados não herdam dependentes. O plano os executa antes do cenário base; requer fixture isolada para cada caso, especialmente se a API aceitar indevidamente a entrada. No MVP expansão só é autorizada em ambiente descartável com opt-in explícito.

## Ambiente separado
Arquivo examples/local.yaml define name, base_url, headers, allowed_secrets, disposable. Não faz parte do manifesto; seleção é feita pelo usuário. Nenhuma credencial literal em arquivo versionado. O manifesto nunca escolhe o destino de rede.

## Compatibilidade
Alterações incompatíveis exigem nova versão. Campos desconhecidos rejeitados. Hash SHA-256 do manifesto original e do plano canônico armazenados. Exportação inclui versão do schema e do motor. Não executar manifesto com versão não suportada.
