# Piloto local do FlowSpec

A API de referência escuta em `127.0.0.1:8080` e mantém os dados em memória até o encerramento. Use apenas dados fictícios. A simulação de pagamentos registra valores inteiros em centavos, sem cartão, provedor externo ou movimentação financeira.

## Executar na raiz do projeto

Em Linux com Go 1.26.8, use um terminal com a porta 8080 livre. Os comandos abaixo criam um diretório temporário para os binários e o histórico. O token descartável vale apenas para esta sessão.

```sh
tmp=$(mktemp -d)
export XDG_STATE_HOME="$tmp/state"
export PILOT_TOKEN="$(cat /proc/sys/kernel/random/uuid)"
go build -o "$tmp/pilot" ./examples/pilot
go build -o "$tmp/flowspec" ./cmd/flowspec
"$tmp/pilot" &
pid=$!
```

Confira se o servidor iniciou sem erro antes de prosseguir no mesmo terminal.

```sh
"$tmp/flowspec" run examples/users.yaml --env examples/pilot/local.yaml --confirm-write
"$tmp/flowspec" run examples/pilot/auth.yaml --env examples/pilot/local.yaml
"$tmp/flowspec" run examples/pilot/payments.yaml --env examples/pilot/local.yaml --confirm-write
kill "$pid"
unset PILOT_TOKEN
```

| Fluxo | Cenários esperados | Limpeza |
|---|---|---|
| Usuários | Criar, rejeitar duplicidade com 409, consultar, atualizar e confirmar persistência | Excluir usuário |
| Autenticação | Recusar acesso anônimo com 401 e verificar o perfil autenticado | Sem escrita |
| Pagamentos | Recusar zero, registrar 1500 centavos, repetir com o mesmo ID, rejeitar conflito com 409 e verificar o valor original | Excluir pagamento |

Cada execução deve retornar código zero. A chave de idempotência vale enquanto o pagamento estiver armazenado. O histórico fica em `$tmp/state/flowspec`. Feche a sessão ao concluir para voltar ao diretório de estado habitual.

## Verificar a detecção de falhas

Execute `go test -race -count=1 -v ./examples/pilot`. Os testes usam portas dinâmicas. Eles consultam os registros após a limpeza e esperam 404. Um teste separado injeta uma resposta 200 para o acesso anônimo, espera código de saída 1 e verifica que o cenário autenticado passou. Depois exporta o relatório, restaura a autenticação e verifica o vínculo do replay com a execução inicial.

## Coleta para o piloto com participantes

O [roadmap](07-roadmap.md) prevê 10 desenvolvedores e 5 APIs de teste. Use ambientes descartáveis autorizados. Para cada sessão, use os mesmos critérios na execução manual e no FlowSpec, alterne a ordem entre participantes e restaure os dados entre execuções. Registre uma linha por sessão em uma planilha local, sem credenciais, URLs privadas ou dados pessoais.

```csv
participante_anonimo,api_anonima,fluxo,ordem,instalacao_s,configuracao_s,primeira_execucao_s,escrita_s,correcao_s,manual_s,flowspec_s,defeitos_injetados,defeitos_detectados,casos_validos,falsos_positivos,reuso_7_dias,chamadas_ia
```

Meça a primeira execução desde o início da instalação. Inclua a escrita e as correções em `flowspec_s` ao comparar as tarefas. Calcule a mediana das reduções individuais `100 × (1 − flowspec_s / manual_s)`. Divida os defeitos detectados pelos injetados e os falsos positivos pelos casos válidos. Desconsidere denominadores iguais a zero e deixe o reuso pendente até o acompanhamento em sete dias.

As metas são instalação abaixo de dois minutos, primeira execução abaixo de cinco minutos, redução mediana de pelo menos 60% e zero chamadas de IA em tempo de execução. Os testes automatizados locais não medem essas metas de uso.
