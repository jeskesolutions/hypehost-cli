<p align="center">
  <a href="https://hypehost.com.br/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hypehost-wordmark.png">
      <img src="docs/assets/hypehost-mark.png" height="52" alt="HypeHost">
    </picture>
  </a>
</p>

<h1 align="center">HypeHost CLI</h1>

<p align="center">
  Consulte sua conta da HypeHost pelo terminal, com saída interativa ou estruturada.
</p>

<p align="center">
  <a href="https://go.dev/dl/"><img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.27 ou mais recente"></a>
  <img src="https://img.shields.io/badge/plataformas-Linux%20%7C%20Windows-171F31" alt="Linux e Windows">
  <a href="LICENSE"><img src="https://img.shields.io/badge/licen%C3%A7a-Apache%202.0-171F31" alt="Licença Apache 2.0"></a>
</p>

## primeiros passos

Instale o [Go 1.27 ou mais recente](https://go.dev/dl/), clone o repositório e execute o CLI.

```sh
git clone https://github.com/jeskesolutions/hypehost-cli.git
cd hypehost-cli
go run .
```

Em um terminal, o assistente pede o idioma e o token conforme necessário. Quando falta o token, ele abre a [página de tokens da HypeHost](https://app.hypehost.com.br/user/api-tokens) no navegador. Crie um token de acesso pessoal, escolha as permissões de que precisa e cole o token no prompt oculto. A senha escolhida no assistente protege o token salvo com AES-256-GCM.

Para gerar um executável e consultar o perfil, use o bloco correspondente ao seu sistema.

**linux**

```sh
go build -o hypehost-cli .
./hypehost-cli me
```

**windows · powershell**

```powershell
go build -o hypehost-cli.exe .
.\hypehost-cli.exe me
```

## comandos

| Comando | Resultado |
| --- | --- |
| `go run . me` | Consulta o nome, o e-mail e os dados disponíveis para as permissões do token. |
| `go run . config` | Mostra o caminho do arquivo e as preferências salvas. |
| `go run . config set --token` | Salva ou atualiza o token criptografado. |
| `go run . --help` | Lista os comandos e as opções disponíveis. |

Use `--return` para escolher o formato de uma execução. Em JSON, YAML ou TOML, stdout contém apenas o documento, pronto para ser redirecionado ou usado em um pipe. O formato `text` exibe o perfil para leitura no terminal.

```sh
go run . me --return json
go run . me --return yaml
go run . me --return toml
```

## configuração

O CLI salva as preferências em `~/.config/hypehost-cli/config.toml` no linux, respeitando `XDG_CONFIG_HOME`, e em `%APPDATA%\hypehost-cli\config.toml` no windows.

```sh
go run . config set --url https://app.hypehost.com.br/api/client --language pt-BR --return-type text
```

Os idiomas disponíveis são português brasileiro (`pt-BR`), espanhol (`es`) e inglês (`en`). A flag `--return` prevalece sobre o formato salvo.

| Variável | Uso |
| --- | --- |
| `HYPEHOST_API_URL` | Sobrescreve a URL base salva da API. |
| `HYPEHOST_API_TOKEN` | Fornece um token bearer e tem prioridade sobre o token salvo. |
| `HYPEHOST_LANG` | Sobrescreve o idioma salvo. |
| `HYPEHOST_CONFIG_PASSPHRASE` | Fornece a senha de criptografia em execuções automatizadas. |
| `HYPEHOST_DEBUG_LOG` | Define o arquivo de diagnóstico HTTP com método, rota, status, duração e resultado. |

## desenvolvimento

```sh
goimports -w -local github.com/jeskesolutions/hypehost-cli main.go internal
golangci-lint run ./...
go test ./...
```

Os catálogos de tradução ficam em [`internal/i18n/locales`](internal/i18n/locales) e são embutidos no executável. As orientações de trabalho ficam no [`AGENTS.md`](AGENTS.md).

## licença

[Apache License 2.0](LICENSE).
