# 01 — PRD: requisitos do produto

## Problema e hipótese
A entrega de uma API exige repetir requisições, preparar dados, conferir erros e compartilhar evidências. Agentes de programação podem entregar código e cenários, mas a validação deve ser independente do modelo. Hipótese: um manifesto curto, compilável e reutilizável reduz o trabalho manual sem custo de inferência.

## Público e jornada
Desenvolvedor backend individual inicialmente; depois QA e equipes de sistemas transacionais. Jornada: implementar tarefa → gerar manifesto a partir de critérios de aceite → revisar plano → selecionar ambiente → executar → investigar falhas → exportar evidências → corrigir e reexecutar.

## Escopo
| ID | Requisito | Prioridade |
|---|---|---|
| FR01 | Importar YAML/JSON e validar schema e semântica | P0 |
| FR02 | Configurar URL, headers e referências a segredos por ambiente | P0 |
| FR03 | Executar HTTP REST, capturar dados e ordenar dependências | P0 |
| FR04 | Validar status, JSON, headers, expressões CEL | P0 |
| FR05 | Expandir casos de campos obrigatórios e limites | P0 |
| FR06 | Exibir plano antes de executar; limitar quantidade de requests | P0 |
| FR07 | Histórico local, relatório JSON/JUnit e replay de fluxo | P0 |
| FR08 | Interface web local e progresso SSE | P0 |
| FR09 | Concorrência explícita e assertions agregadas | P1 |
| FR10 | Importar OpenAPI e mapear critérios de aceite | P1 |
| FR11 | Comparar ambientes e máquinas de estados | P1 |
| FR12 | Kafka, SQS, SQL, gRPC, runners remotos | P2 |

P0 define o MVP. Não inclui login SaaS, IA interna, testes de carga, cobrança, sincronização, Kubernetes ou execução de scripts arbitrários. Concorrência interna do scheduler pode existir no MVP, mas testes sincronizados de corrida ficam P1.

## Requisitos não funcionais
- Offline para compilação, UI e histórico; execução exige acesso à API alvo. Nenhuma telemetria externa por padrão.
- Binário Linux amd64 primeiro; Windows/macOS após testes de distribuição. Meta de instalação inferior a 2 min.
- Limites iniciais: manifesto 1 MiB, 500 cenários compilados, 1 MiB por resposta, 10 workers no máximo, timeout padrão 5 s, execução total 10 min. Configuráveis dentro de limites de segurança.
- Reprodutibilidade: plano, versão do motor, seed e hash do manifesto registrados; não promete reproduzir estado externo.
- Interface em português inicialmente; IDs e contratos técnicos em inglês.

## Aceite do produto
Executar uma API CRUD real local, detectar uma falha proposital, preservar os casos independentes, limpar recursos, exportar relatório sanitizado e reexecutar sem serviços externos. Uma resposta 409 esperada é sucesso. A aprovação só cobre os critérios efetivamente verificados.
