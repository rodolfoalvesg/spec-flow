# 07 — Backlog, entregas e validação

Estimativa de 6 semanas em tempo integral, sujeita a spike e disponibilidade. Cada milestone termina com demonstração real e testes verdes.

| ID | Semana | Entrega | Critério de aceite |
|---|---|---|---|
| M1.1 | 1 | Schema e parser | Exemplo válido; entradas inválidas rejeitadas |
| M1.2 | 1 | Executor HTTP | GET/POST reais via httptest, timeout e limite |
| M2.1 | 2 | DAG e templates | CRUD ordenado, captura ID, ciclo rejeitado |
| M2.2 | 2 | Assertions e cleanup | 409 passa; falha bloqueia dependente; cleanup roda |
| M3.1 | 3 | Expansão | Casos de fronteira e ausência com proveniência |
| M3.2 | 3 | CLI e plano | validate/plan/run com exit codes e confirmação |
| M4.1 | 4 | SQLite | Histórico imutável, migração e recuperação |
| M4.2 | 4 | Relatórios/replay | JSON/JUnit sanitizados, novo run vinculado |
| M5.1 | 5 | API e UI | Importar, selecionar ambiente, preview, executar |
| M5.2 | 5 | SSE e detalhes | Progresso real, cancelamento, reconexão |
| M6.1 | 6 | Segurança | Testes de rede, CSRF, redação, limites |
| M6.2 | 6 | Distribuição | Binário Linux único, instalação documentada |
| M6.3 | 6 | Piloto | CRUD, auth e pagamento em APIs reais de teste |

## Definition of Done
Código revisado, testes automatizados, documentação e schema atualizados, sem segredos, erros tipados, compatibilidade verificada, demonstração local. Nenhuma tarefa é concluída apenas porque a IA afirmou que funciona. P1 somente após P0 aceito: concorrência sincronizada, OpenAPI, diff, máquinas de estados; P2 executores distribuídos e SaaS.

## Experimento de produto
Recrutar 10 desenvolvedores e testar 5 APIs reais. Medir tempo de configuração, tempo de validação manual versus ferramenta para os mesmos critérios, taxa de falhas detectadas em defeitos semeados, falsos positivos e reuso semanal. Meta hipotética: instalação <2 min, primeira execução <5 min, redução mediana de tempo >=60%, zero chamadas de IA runtime. Registrar também esforço de escrever manifesto e corrigir testes. Se a expansão não poupar tempo, reduzir escopo e priorizar integração com ferramentas existentes.

## Custos e riscos
Sem serviços obrigatórios pagos; custos reais de desenvolvimento, máquina, energia, distribuição e manutenção permanecem. Riscos: concorrentes maduros, DSL complexa, oráculo incorreto, dados residuais, segurança de runner, custo de suporte multiplataforma. Mitigação: spike comparativo com Hurl/Step CI, schema pequeno, critérios independentes, fixtures descartáveis, piloto Linux primeiro. Não iniciar nuvem até haver uso recorrente e demanda por compartilhamento.

## Questões abertas
Nome e marca; licença do produto e dependências; driver SQLite e bibliotecas YAML/schema; UX de autenticação local; formato definitivo de expansão; política de retenção ajustável. Decisões provisórias devem ser registradas em ADR antes de alterar contratos.
