# AGENTS.md

## Resumo do projeto

AtlasHub e um aplicativo desktop feito em Go com Fyne.
Ele usa uma unica janela principal, navegacao por paginas e um timer de tarefas.
Interface atual esta em portugues.

## Stack

- Go 1.26.1, conforme `.tool-versions`.
- Modulo Go: `atlasHub`, definido em `go.mod`.
- Fyne v2.8.5, obtido pelo modulo `fyne.io/fyne/v2`.
- Persistencia local via JSON no diretorio de configuracao do usuario.
- Builds multiplataforma via `fyne-cross`.

## Estrutura

- `cmd/main.go`: cria o app Fyne, a janela, a navegação e a tela inicial.
- `cmd/route_buttons.go`: conecta botoes de navegacao ao conteudo do stack.
- `internal/screens/tasks/`: tela de tarefas, persistencia JSON e temporizador.
- `internal/screens/screensaver/`: tela de descanso e temporizador de inatividade.
- `internal/screens/layouts/`: layouts reutilizaveis.
- `internal/screens/pomodoro/`: pacote reservado; atualmente vazio.
- `internal/screens/usdbrl/`: consulta de cotacao USD-BRL.
- `static/`: imagens e recursos Go gerados com `fyne.StaticResource`.

## Comandos

Instale o toolchain Go antes de executar o projeto.

```bash
make run
```

Executa o aplicativo com `go run ./cmd`.

```bash
go test ./...
```

Executa todos os testes Go.

```bash
gofmt -w <arquivos-go>
```

Formata arquivos alterados.

```bash
make build
```

Gera builds Linux AMD64 e Windows via `fyne-cross`.

```bash
make build-linux
make build-windows
```

Gera apenas uma plataforma.

## Testes

Use testes unitarios existentes e adicione testes para regras novas ou alteradas.
Os testes ficam ao lado do codigo dentro de pacotes Go.
Prefira `t.TempDir()` para arquivos temporarios.
Nao use o diretorio real de configuracao do usuario em testes.

Coberturas relevantes:

- persistencia e validacao de tarefas;
- limites e ajuste da duracao;
- stopwatch e countdown;
- pausa, retomada e finalizacao do timer;
- validacao de layouts.

## Arquitetura e convencoes

- Mantenha regras puras em funcoes pequenas sempre que possivel.
- UI Fyne permanece em `cmd` ou em `internal/screens`.
- Evite executar trabalho lento diretamente em callbacks da interface.
- Atualize widgets Fyne a partir da thread da interface.
  O codigo usa `fyne.Do` ao receber atualizacoes do ticker.
- Preserve o contexto de cancelamento e o fechamento de tickers ao criar ou modificar telas.
- Nao use goroutines sem uma forma clara de encerramento.
- Retorne erros explicitos e use `%w` ao adicionar contexto.
- Mantenha nomes Go claros. O codigo atual mistura termos em ingles e portugues na interface, mas nomes internos seguem nomes de pacote e arquivos Go.

## Navegacao

`cmd/main.go` cria um `fyne.Container` de tipo stack.
Cada pagina substitui os objetos exibidos no stack.
`configureRouteButtons` centraliza a navegacao.
Toda navegacao usa `resetTimer` para reiniciar a inatividade da tela de descanso.

Ao alterar telas, mantenha:

- tela inicial;
- pagina Authenticator;
- pagina Tasks;
- pagina de descanso;
- retorno para Home.

## Timer e tarefas

A tela de tarefas usa:

- stopwatch quando a duracao configurada e zero;
- countdown quando a duracao e maior que zero;
- horas entre 0 e 99;
- minutos e segundos entre 0 e 59.

`timerState` armazena modo, duracao, tempo acumulado, inicio e estado de execucao.
Usar `time.Now()` como parametro permite testar o timer sem sleeps reais.

## Persistencia

Tarefas sao persistidas em:

```text
<diretorio de configuracao>/AtlasHub/tasks.json
```

O formato e uma lista JSON de objetos `{ "name": "..." }`.
O nome da tarefa:

- nao pode ficar vazio;
- e validado apos `strings.TrimSpace`;
- nao pode repetir outro nome, ignorando caixa e espacos externos;
- e salvo atomicamente em arquivo temporario antes do rename.

O arquivo final usa permissao `0600`.
Preserve essa protecao ao alterar o armazenamento.

## Rede

`internal/screens/usdbrl/usdbrl.go` consulta a API AwesomeAPI com timeout de 5 segundos.
Use timeout em novas chamadas HTTP.
Valide status HTTP e campos recebidos antes de usar dados externos.
Converta strings de numero somente depois de validar o formato.

Observacao: o diretorio e `usdbrl`, mas o pacote declarado e `udsbrl`.
Mantenha ou corrija ambos conscientemente ao referenciar o pacote.

## Recursos

Imagens principais ficam em `static/`.
Os arquivos Go em `static/` incorporam os PNGs como `fyne.StaticResource`.
Nao edite byte arrays gerados manualmente.
Altere o PNG correspondente e regenere o recurso quando houver uma ferramenta de geracao disponivel.

Arquivos com nomes gerados devem ser tratados como artefatos de build.

## Build multiplataforma

O Makefile usa `go run github.com/fyne-io/fyne-cross@latest`.
Pode haver download de imagens e dependencias durante a primeira build.
O diretório `fyne-cross/` contem binarios e arquivos temporarios gerados.
Nao altere esses artefatos salvo para uma tarefa de build ou release.

## Regras para mudancas

- Leia o codigo e os testes relacionados antes de editar.
- Faca mudancas pequenas e focadas.
- Adicione ou ajuste testes no mesmo pacote da alteracao.
- Execute `gofmt` nos arquivos Go alterados.
- Execute `go test ./...` antes de concluir.
- Execute `make run` somente quando precisar validar o comportamento visual ou Fyne em ambiente grafico.
- Evite alterar textos da interface sem necessidade.
- Evite reformatar arquivos nao relacionados.
- Nao commitifique nem apague artefatos existentes em `fyne-cross/`.
- Preserve alteracoes locais ja presentes na worktree.
- Antes de concluir, informe os testes executados e o resultado.
