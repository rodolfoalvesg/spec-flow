# FlowSpec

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
