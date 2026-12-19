# instruções para agentes

escreva traços de pontuação com o hífen ASCII (`-`) na documentação, nos comentários e nas mensagens do CLI.

## trabalho em Go

- use as skills de Go instaladas em `~/.agents/skills`. para comandos, consulte `golang-cli` e `golang-spf13-cobra`. para mudanças em credenciais ou no transporte HTTP, consulte `golang-security` e `golang-error-handling`.
- use Context7 antes de trabalhar com bibliotecas, SDKs, APIs ou ferramentas. resolva o identificador da biblioteca e consulte a documentação do tópico e da versão usados no projeto. se o Context7 estiver indisponível, consulte a documentação oficial.
- separe blocos de controle e retornos finais das etapas ao redor com uma linha em branco. documente APIs exportadas com GoDoc e explique decisões internas que afetam a manutenção.
- formate os arquivos Go alterados com `goimports -w -local github.com/jeskesolutions/hypehost-cli <arquivos>`. valide com `golangci-lint run ./...` e `go test ./...`. ao alterar integração com terminal, navegador ou arquivos, confira o comportamento no linux e a compilação para windows.

## contratos do CLI

- reutilize o cliente em `internal/api` para chamadas à API. mantenha a autenticação bearer, o timeout e as diretivas de cache. limite o diagnóstico HTTP a método, rota, status, duração e resultado.
- use o bubble tea para interfaces interativas e para a saída de terminal. mantenha o banner antes do conteúdo legível. reserve stdout para o documento JSON, YAML ou TOML quando o usuário escolher um formato com `--return`.
- escreva as mensagens em minúsculas e mantenha siglas técnicas como HTTP, DNS e JSON em maiúsculas. atualize os três catálogos TOML em `internal/i18n/locales` ao alterar mensagens e preserve os argumentos das interpolações.
- reutilize `internal/config` para os caminhos, as gravações e a criptografia do token. mantenha a precedência das variáveis de ambiente e de `--return` sobre os valores salvos.

ao alterar o uso de um comando, atualize o exemplo correspondente no [README](README.md) e execute-o para conferir o resultado.
