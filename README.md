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
  Gerencie seus servidores cloud e consulte bare metal, notificações e tickets pelo terminal.
</p>

<p align="center">
  <a href="https://github.com/jeskesolutions/hypehost-cli/releases">releases</a>
  · Linux, FreeBSD e Windows
  · zero telemetria
</p>

<p align="center">
  <strong>Português (Brasil)</strong> · <a href="README.en.md">English</a> · <a href="README.es.md">Español</a>
</p>

## instalação

O instalador baixa o binário AMD64 ou ARM64 da [release estável mais recente](https://github.com/jeskesolutions/hypehost-cli/releases/latest) e verifica o SHA-256 antes de instalá-lo.

### linux e freebsd

**com curl**

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

**com wget**

```sh
wget -O- https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

O binário fica em `~/.local/bin`. Adicione esse diretório ao `PATH` da sessão e consulte seu perfil.

```sh
export PATH="$HOME/.local/bin:$PATH"
hypehost-cli me
```

### windows

No PowerShell, baixe o instalador com `curl.exe` ou `wget.exe`.

```powershell
curl.exe -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1 -o install.ps1
```

```powershell
wget.exe -O install.ps1 https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1
```

Execute o instalador e adicione o diretório do binário ao `PATH` da sessão.

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
$env:Path = "$env:LOCALAPPDATA\hypehost-cli\bin;$env:Path"
hypehost-cli me
```

## atualização

Execute o comando abaixo para atualizar o binário instalado para a última release estável.

```sh
hypehost-cli update
```

O comando usa a release pública do GitHub e verifica o SHA-256 do binário antes de instalá-lo. Você pode executá-lo antes da configuração inicial. Use `--return json` para consultar o resultado em automações.

Para exigir também a atestação da CI, autentique-se no [GitHub CLI](https://cli.github.com/) e use `HYPEHOST_VERIFY_PROVENANCE=1 hypehost-cli update` no Linux e no FreeBSD. No PowerShell, defina `$env:HYPEHOST_VERIFY_PROVENANCE = '1'` antes de rodar `hypehost-cli update`. No Windows, o executável anterior pode ficar em `hypehost-cli.exe.update-backup` até a próxima substituição.

## primeiro acesso

Na primeira execução em um terminal, o CLI mostra **configuração inicial** e orienta você pelos passos que faltam.

1. Escolha o idioma com as setas e pressione `enter`.
2. Quando o CLI abrir a [página de tokens da HypeHost](https://app.hypehost.com.br/user/api-tokens), crie um token com as permissões que você vai usar e copie-o.
3. Cole o token no prompt oculto do terminal e pressione `enter` para concluir.

## comandos

Execute `hypehost-cli` em um terminal para abrir o menu. Use as setas para navegar, `enter` para abrir um grupo ou selecionar um comando e `esc` para voltar. Preencha os argumentos e as opções que precisar e selecione **executar**. Para ver a lista em texto, use `hypehost-cli --help`.

Antes de executar um comando da API, o CLI consulta `GET /api/client/v1/me` para validar o token. No terminal, ele saúda você pelo nome e anuncia a ação. Se a consulta falhar, a ação é interrompida.

| comando | resultado |
| --- | --- |
| `hypehost-cli me` | consulta o nome, o e-mail e os dados disponíveis para o token. |
| `hypehost-cli cloud list` | lista seus servidores cloud. |
| `hypehost-cli cloud show a1b2c3d4` | consulta os detalhes de um servidor cloud. |
| `hypehost-cli baremetal list` | lista seus servidores bare metal. |
| `hypehost-cli notifications list` | lista suas notificações não lidas. |
| `hypehost-cli tickets list` | lista seus tickets de suporte. |
| `hypehost-cli config` | mostra a localização e as preferências da configuração. |
| `hypehost-cli` | abre o menu interativo de comandos e subcomandos. |

Substitua os identificadores de exemplo pelos retornados nas listagens. Use `--help` em qualquer subcomando para ver seus argumentos e opções.

```sh
hypehost-cli cloud list --page 1 --per-page 15
hypehost-cli cloud metrics a1b2c3d4 --timeframe week
hypehost-cli tickets show 123
```

<details>
<summary>catálogo de comandos da API</summary>

| grupo | subcomandos |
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

A disponibilidade das rotas da API v1 depende da instância e das permissões do token. Operações com corpo JSON aceitam `--body-file arquivo.json` ou `--body-file -` para ler de stdin. Flags explícitas prevalecem sobre o arquivo. Envie `password` e `password_confirmation` no corpo JSON para trocar a senha ou reinstalar o sistema. Na restauração de backup, `--confirm` autoriza sobrescrever os dados atuais.

</details>

## formatos de saída

Por padrão, o CLI exibe o banner e a resposta em texto. Use `--return` para obter JSON, YAML ou TOML em stdout, pronto para redirecionar ou usar em um pipe.

```sh
hypehost-cli me --return json
hypehost-cli baremetal hardware b2c3d4e5 --return yaml
hypehost-cli notifications list --return toml
```

Em TOML, listas na raiz ficam sob a chave `data` e campos `null` são omitidos. Tamanhos e taxas são formatados para leitura no modo texto, como `80 GiB` e `100 Mbit/s`. A saída estruturada contém os valores numéricos da API.

## configuração

A configuração fica em `~/.config/hypehost-cli/config.toml` no Linux e no FreeBSD, respeitando `XDG_CONFIG_HOME`, e em `%APPDATA%\hypehost-cli\config.toml` no Windows.

```sh
hypehost-cli config set --language pt-BR --return-type text
hypehost-cli config set --url https://app.hypehost.com.br/api/client
hypehost-cli config set --token
hypehost-cli config set --protect-token
```

Os idiomas disponíveis são português brasileiro (`pt-BR`), espanhol (`es`) e inglês (`en`). A flag `--return` prevalece sobre o formato salvo.

Por padrão, o token é salvo em texto simples no campo `token`. A opção `--protect-token` protege o token salvo com senha e armazena o valor criptografado com AES-256-GCM em `token_encrypted`. Use `hypehost-cli config set --token --protect-token` para proteger um novo token ao salvá-lo. O CLI pede a senha para carregar um token protegido. Use `hypehost-cli config set --protect-token=false` para voltar ao armazenamento em texto simples e confirme a senha atual.

| variável | efeito |
| --- | --- |
| `HYPEHOST_API_URL` | substitui a URL base da API salva. |
| `HYPEHOST_API_TOKEN` | fornece o token bearer com prioridade sobre o token salvo. |
| `HYPEHOST_LANG` | substitui o idioma salvo. |
| `HYPEHOST_CONFIG_PASSPHRASE` | fornece a senha para proteger ou desbloquear o token em automações. |
| `HYPEHOST_DEBUG_LOG` | grava o diagnóstico HTTP em um arquivo separado no caminho indicado. |

## logs e cores

No terminal, erros aparecem em vermelho, confirmações em verde, avisos em amarelo e mensagens de debug em magenta. Use `hypehost-cli me --debug` para ver o diagnóstico HTTP em stderr. Os registros HTTP se limitam a método, rota com marcadores, status, duração e resultado. A saída de `--return` continua disponível em stdout para scripts.

Para salvar os logs de comandos em arquivo, ative a opção na configuração.

```sh
hypehost-cli config set --log-to-file
```

O CLI grava um registro JSON por linha em `~/.config/hypehost-cli/hypehost-cli.log` no Linux e no FreeBSD, respeitando `XDG_CONFIG_HOME`, e em `%APPDATA%\hypehost-cli\hypehost-cli.log` no Windows. Com a gravação ativa, `--debug` envia o diagnóstico HTTP para esse arquivo. Para desativá-la, use `hypehost-cli config set --log-to-file=false`.

### HTTP 403 ao consultar a API

Quando a API retorna HTTP 403 para o token salvo, o CLI remove essa credencial da configuração local e mostra em vermelho o comando para reativar o acesso. Salve um token válido com `hypehost-cli config set --token` ou use `--protect-token` para proteger o novo token com senha. Se a credencial veio de `HYPEHOST_API_TOKEN`, atualize essa variável.

Use `hypehost-cli me --debug` para ver o status e o resultado da chamada. O resultado `cloudflare_challenge` indica que o Cloudflare devolveu uma página de desafio de navegador no lugar da resposta da API. O administrador da zona pode localizar o evento para `/api/client/v1/me` em Security Events e revisar a política de desafio para o tráfego da API. [Como o Cloudflare identifica respostas de desafio](https://developers.cloudflare.com/cloudflare-challenges/challenge-types/challenge-pages/detect-response/)

## versão e procedência

Use `HYPEHOST_VERSION` para escolher uma tag publicada e `HYPEHOST_INSTALL_DIR` para mudar o diretório do executável. O instalador em PowerShell também aceita `-Version` e `-InstallDir`.

Para verificar o instalador antes de executá-lo, baixe o arquivo de uma tag específica e valide sua atestação com o [GitHub CLI](https://cli.github.com/) autenticado. No exemplo, substitua `v0.1.0` por uma tag publicada. `HYPEHOST_VERIFY_PROVENANCE=1` exige também a atestação do binário antes de instalá-lo.

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/download/v0.1.0/install.sh -o install.sh &&
  gh attestation verify ./install.sh --repo jeskesolutions/hypehost-cli \
    --signer-workflow jeskesolutions/hypehost-cli/.github/workflows/ci.yml \
    --source-ref refs/tags/v0.1.0 --deny-self-hosted-runners &&
  HYPEHOST_VERSION=v0.1.0 HYPEHOST_VERIFY_PROVENANCE=1 sh ./install.sh
```

No Windows, verifique `install.ps1` e defina `$env:HYPEHOST_VERIFY_PROVENANCE = '1'` antes de executar o instalador. Use a mesma tag na verificação e na instalação.

## desenvolvimento

Para compilar a partir do código-fonte, instale [Go 1.27 ou mais recente](https://go.dev/dl/).

```sh
git clone https://github.com/jeskesolutions/hypehost-cli.git
cd hypehost-cli
go build -o hypehost-cli .
./hypehost-cli me
```

No Windows, compile com `go build -o hypehost-cli.exe .` e execute `.\hypehost-cli.exe me`.

```sh
goimports -w -local github.com/jeskesolutions/hypehost-cli main.go internal pkg
golangci-lint run ./...
go test ./...
```

Os catálogos TOML são embutidos no executável e ficam em [`internal/i18n/locales`](internal/i18n/locales). As categorias de erro reutilizáveis ficam em [`pkg/errors`](pkg/errors). Consulte o [`AGENTS.md`](AGENTS.md) para as orientações do projeto.

A [CI](.github/workflows/ci.yml) roda testes em Linux e Windows, compila os seis binários e atesta os artefatos. O [workflow de release](.github/workflows/release.yml) publica binários, instaladores, licença e `checksums.txt` para tags de commits da `main`. Tags com sufixo, como `v0.1.0-rc.1`, geram pré-releases.

## licença

[Apache License 2.0](LICENSE).
