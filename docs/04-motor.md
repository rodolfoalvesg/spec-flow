# 04 — Motor de execução e geração

## Compilação
1. Limitar tamanho, parse seguro, validar JSON Schema.
2. Validar IDs, referências, tipos de operadores, templates, CEL, políticas de ambiente.
3. Expandir regras e registrar proveniência (scenario_id, rule_index, mutation).
4. Construir DAG com dependências explícitas; Kahn com desempate por ordem declarada; detectar ciclos e referências inexistentes.
5. Validar dependências transitivas de capturas, colisões, orçamento de requests e cleanup.
6. Emitir plano imutável e hash. `plan` nunca envia requests.

## Execução
Scheduler MVP sequencial; selecionar primeiro nó pronto pela ordem do plano. Se dependência terminal não PASSED, marcar BLOCKED; nós independentes continuam. Resolver variáveis, aplicar política de destino, executar request com timeout, ler corpo limitado, avaliar assertions, publicar capturas atomicamente, persistir resultado sanitizado. Emitir evento por transição. Ao cancelar, não iniciar novos nós; marcar pendentes CANCELLED e tentar cleanup com contexto separado limitado a 30 s. Falha de armazenamento encerra execução com ERROR; não ocultar efeitos já ocorridos.

Estados: PENDING → RUNNING → PASSED | FAILED | ERROR | CANCELLED. PENDING → BLOCKED | SKIPPED | CANCELLED. Estados terminais imutáveis. FAILED é divergência de expectativa; ERROR é impossibilidade de avaliar (rede, parse, variável, persistência). Resultado global: ERROR se falha técnica ou cleanup falhou; CANCELLED se cancelado sem erro; FAILED se falha ou bloqueio obrigatório; PASSED apenas se todos os cenários obrigatórios passaram. SKIPPED de cleanup por ausência de recurso é registrado sem reprovar automaticamente.

## HTTP
TLS validado, redirects desativados, proxy do ambiente desativado por padrão, sem retry automático. Limitar corpo descomprimido; exceder limite = ERROR. Status 4xx/5xx não é erro de transporte. Content-Type application/json quando body presente; resposta JSON parseada somente quando necessária. Headers repetidos preservados. Duração monotônica inclui leitura do corpo. Context cancela request. Sem cookies compartilhados implicitamente.

## Dados e replay
Seed e run ID registrados; geração de e-mail e UUID estável para combinação seed/run ID/nome da variável. Replay padrão recompila snapshot e cria novo run ID, novas fixtures e captura novos IDs. Modo de reprodução exata de entradas somente mediante confirmação em ambiente descartável; não reutiliza tokens, nem promete reproduzir estado externo. Exportar plano, cenário falho, dependências ancestrais, assertions, respostas sanitizadas e instruções de fixture. Não exportar segredo.

## Evolução P1
- Scheduler paralelo: coordenador único, workers limitados, contexto por cenário, capturas publicadas atomicamente. Grupos de corrida com barreira de início, assertions agregadas e fixtures isoladas; simultaneidade não garante interleaving específico.
- OpenAPI: importar schema e restrições; resultados esperados de erro explicitamente mapeados. Não inferir regras de negócio.
- Pairwise: algoritmo de cobertura de pares com restrições e teto de casos; não garante cobertura de interações de ordem superior.
- Máquinas de estados: BFS para alcançar estado, executar ação mapeada, observar estado real; transições inválidas exigem status e estado esperado; fixture nova por caminho.
- Comparação de ambientes: normalização explícita de campos dinâmicos; escrita somente em ambientes descartáveis autorizados.
