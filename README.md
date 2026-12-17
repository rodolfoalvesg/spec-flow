# FlowSpec

Implementação inicial do [roadmap](docs/07-roadmap.md). O pacote Go `internal/manifest` oferece `manifest.Parse(io.Reader)` para ler e validar o [manifesto v1](docs/03-manifesto.md). O resultado contém o SHA-256 dos bytes originais. Entradas inválidas retornam `*manifest.ParseError`.

Com Go 1.26.8, execute os testes na raiz do projeto.

```sh
go test ./...
go test ./internal/manifest -run TestUsers -v
```

O segundo comando valida [o exemplo de usuários](examples/users.yaml) sem executar requisições. O [perfil local](examples/local.yaml) é um arquivo separado. O executor HTTP e a CLI ainda estão no roadmap.
