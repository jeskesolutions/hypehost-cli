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
  Gerencie servidores cloud, consulte bare metal, notificações e tickets da HypeHost pelo terminal.
</p>

<p align="center">
  <a href="https://go.dev/dl/"><img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.27 ou mais recente"></a>
  <img src="https://img.shields.io/badge/plataformas-Linux%20%7C%20Windows%20%7C%20FreeBSD-171F31" alt="Linux, Windows e FreeBSD">
  <a href="LICENSE"><img src="https://img.shields.io/badge/licen%C3%A7a-Apache%202.0-171F31" alt="Licença Apache 2.0"></a>
</p>

O CLI tem **zero telemetria**. O diagnóstico HTTP é opcional e fica no arquivo local indicado em `HYPEHOST_DEBUG_LOG`.

## instalação

Os instaladores baixam o binário AMD64 ou ARM64 da [release estável mais recente](https://github.com/jeskesolutions/hypehost-cli/releases/latest) e verificam seu SHA-256 antes de instalá-lo. Para verificar também a origem dos arquivos, siga a [verificação de procedência](#verificação-de-procedência).

### linux e freebsd

Use curl ou wget.

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh -o install.sh && sh install.sh
```

```sh
wget -qO install.sh https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh && sh install.sh
```

No freebsd, também é possível usar `fetch` para baixar o instalador.

```sh
fetch -o install.sh https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh && sh install.sh
```

O executável fica em `~/.local/bin`. Inclua o diretório no `PATH` da sessão para rodar o comando pelo nome.

```sh
export PATH="$HOME/.local/bin:$PATH"
hypehost-cli
```

### windows · powershell

Baixe o instalador com `curl.exe` ou, se estiver instalado, `wget.exe`.

```powershell
curl.exe -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1 -o install.ps1
```

```powershell
wget.exe -qO install.ps1 https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1
```

Execute o instalador e abra o CLI.

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
& "$env:LOCALAPPDATA\hypehost-cli\bin\hypehost-cli.exe"
```

Use `HYPEHOST_VERSION` com uma tag publicada, como `v0.1.0`, para escolher a versão e `HYPEHOST_INSTALL_DIR` para escolher o diretório de instalação. No powershell, também é possível passar `-Version` e `-InstallDir`. Para baixar o instalador de uma tag específica, use `/releases/download/<tag>/` na URL.

### verificação de procedência

Para verificar o instalador antes de executá-lo, use o [GitHub CLI](https://cli.github.com/) autenticado com acesso de leitura ao repositório. Substitua a tag pela versão que baixou e use `install.ps1` no windows.

```sh
gh attestation verify ./install.sh --repo jeskesolutions/hypehost-cli --signer-workflow jeskesolutions/hypehost-cli/.github/workflows/ci.yml --source-ref refs/tags/v0.1.0 --deny-self-hosted-runners
```

Defina `HYPEHOST_VERIFY_PROVENANCE=1` ao executar o instalador para exigir a atestação do binário pela CI da tag selecionada. O instalador interrompe a atualização se a verificação falhar.

### instalação a partir do código

Instale o [Go 1.27 ou mais recente](https://go.dev/dl/), clone o repositório e execute o CLI.

```sh
git clone https://github.com/jeskesolutions/hypehost-cli.git
cd hypehost-cli
go run .
```

Em um terminal, o assistente pede o idioma e o token conforme necessário. Quando falta o token, ele abre a [página de tokens da HypeHost](https://app.hypehost.com.br/user/api-tokens) no navegador. Crie um token de acesso pessoal, escolha as permissões de que precisa e cole o token no prompt oculto.

Para gerar um executável e consultar o perfil, use o bloco correspondente ao seu sistema.

**linux e freebsd**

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
| `go run . config set --token` | Salva ou atualiza o token. |
| `go run . config set --protect-token` | Protege o token com senha. |
| `go run . --help` | Lista os comandos e as opções disponíveis. |

Os comandos abaixo correspondem ao catálogo da API v1. A disponibilidade de cada rota e as permissões exigidas dependem da instância da API e do token.

| Grupo | Subcomandos |
| --- | --- |
| `notifications` | `list`, `read`, `read-all` |
| `cloud` | `list`, `show`, `power`, `hostname`, `volumes`, `activities`, `resources`, `metrics` |
| `cloud network` | `show`, `primary`, `reverse`, `bgp` |
| `cloud access` | `show`, `password`, `console` |
| `cloud reinstall` | `options`, `run` |
| `cloud firewall` | `show`, `create`, `batch`, `options`, `reorder`, `update`, `toggle`, `delete`, `flush` |
| `cloud rescue` | `show`, `enable`, `disable`, `execute` |
| `cloud backups` | `list`, `create`, `restore`, `restore-status`, `delete` |
| `baremetal` | `list`, `show`, `hardware` |
| `baremetal network` | `show`, `reverse` |
| `tickets` | `list`, `show` |

Use `--help` no grupo ou subcomando para consultar os argumentos e as flags. Em comandos com paginação, use `--page` e `--per-page`. Em métricas, `--timeframe` aceita `hour`, `day`, `week` e `month`.

```sh
go run . cloud list --page 1 --per-page 15
go run . cloud metrics a1b2c3d4 --timeframe week --return json
go run . baremetal hardware b2c3d4e5 --return yaml
go run . notifications list --return toml
go run . tickets show 123
```

Em operações com corpo JSON, use as flags do comando ou `--body-file caminho.json`. Use `--body-file -` para ler de stdin. As flags informadas têm prioridade sobre os campos correspondentes no JSON. Informe `password` e `password_confirmation` pelo corpo JSON nas operações de senha e reinstalação. Na restauração de backup, `--confirm` autoriza a sobrescrita dos dados atuais.

```sh
go run . cloud firewall batch a1b2c3d4 --body-file regras.json
go run . cloud backups restore a1b2c3d4 a8cc40c7-95c9-4a48-a644-2417be79ceee --confirm
```

## formatos de saída

Use `--return` para escolher o formato de uma execução. O formato `text` mostra o banner e a resposta no terminal. Em JSON, YAML ou TOML, stdout contém apenas o documento, pronto para ser redirecionado ou usado em um pipe. Em TOML, listas na raiz ficam sob `data` e campos `null` são omitidos.

No terminal, tamanhos em bytes aparecem em unidades como `80 GiB`, taxas de disco em `kB/s` e taxas de rede em `Mbit/s`. Os formatos estruturados usam os valores numéricos da API.

```sh
go run . me --return json
go run . me --return yaml
go run . me --return toml
```

## configuração

O CLI salva as preferências em `~/.config/hypehost-cli/config.toml` no linux e no freebsd, respeitando `XDG_CONFIG_HOME`, e em `%APPDATA%\hypehost-cli\config.toml` no windows.

```sh
go run . config set --url https://app.hypehost.com.br/api/client --language pt-BR --return-type text
```

Os idiomas disponíveis são português brasileiro (`pt-BR`), espanhol (`es`) e inglês (`en`). A flag `--return` prevalece sobre o formato salvo.

### token da API

Por padrão, o token é gravado em texto simples no campo `token` de `config.toml`. Para proteger um token já salvo, execute o comando abaixo e confirme a senha no prompt oculto.

```sh
go run . config set --protect-token
```

Para salvar um novo token com proteção, use `go run . config set --token --protect-token`. O token protegido é gravado em `token_encrypted` com AES-256-GCM. Ao abrir o CLI em um terminal ou executar um comando da API, informe a senha para desbloqueá-lo em memória durante aquela execução.

O CLI também reconhece tokens protegidos por versões anteriores. Para voltar ao armazenamento em texto simples, use `go run . config set --protect-token=false` e informe a senha atual.

| Variável | Uso |
| --- | --- |
| `HYPEHOST_API_URL` | Sobrescreve a URL base salva da API. |
| `HYPEHOST_API_TOKEN` | Fornece um token bearer e tem prioridade sobre o token salvo. |
| `HYPEHOST_LANG` | Sobrescreve o idioma salvo. |
| `HYPEHOST_CONFIG_PASSPHRASE` | Fornece a senha para proteger ou desbloquear o token em execuções automatizadas. |
| `HYPEHOST_DEBUG_LOG` | Define o arquivo de diagnóstico HTTP com método, rota, status, duração e resultado. |

## desenvolvimento

```sh
goimports -w -local github.com/jeskesolutions/hypehost-cli main.go internal
golangci-lint run ./...
go test ./...
```

Os catálogos de tradução ficam em [`internal/i18n/locales`](internal/i18n/locales) e são embutidos no executável. As orientações de trabalho ficam no [`AGENTS.md`](AGENTS.md).

O pacote público [`pkg/errors`](pkg/errors) reúne as categorias de erro do CLI. Importe-o como `hypeerrors` e use `errors.Is(err, hypeerrors.ErrInvalidInput)` para verificar uma categoria. Use `errors.As` com `hypeerrors.HTTPError` para obter o código HTTP por `StatusCode()`. A mensagem exibida pelo CLI segue o idioma configurado, e a causa original continua disponível via `errors.Unwrap`.

O [workflow de CI](.github/workflows/ci.yml) roda testes no linux e no windows, verifica o código e gera os binários das seis combinações de sistema e arquitetura. Ao enviar uma tag como `v0.1.0`, o [workflow de release](.github/workflows/release.yml) publica os binários, instaladores, licença e `checksums.txt`. Tags com sufixo, como `v0.1.0-rc.1`, geram pré-releases.

O workflow de release exige um commit da `main`. O build verifica os módulos Go, e um job separado atesta e verifica os arquivos. A publicação usa o `GITHUB_TOKEN` temporário em um runner separado para conferir o artefato exato e publicar os arquivos permitidos.

O repositório limita as alterações na `main` e nas tags a administradores, exige Actions fixadas por SHA e bloqueia pushes que contenham credenciais detectadas. O GitHub bloqueia alterações nos arquivos e na tag de uma release imutável após a publicação.

## licença

[Apache License 2.0](LICENSE).
