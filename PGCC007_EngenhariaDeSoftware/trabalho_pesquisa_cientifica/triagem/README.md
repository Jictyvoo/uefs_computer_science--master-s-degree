# Triagem

Triagem por título e resumo dos artigos das linhas 3251 a 3900 de
`planilhas/articles.xlsx` (exportação do Parsifal). O intervalo, os caminhos e os
critérios ficam em `config.json`.

```bash
go build -o bin/triagem ./cmd/triagem
./bin/triagem pending                         # linhas ainda sem decisão
./bin/triagem show                            # ficha do próximo artigo pendente
./bin/triagem show -row 3300                  # ficha de um artigo específico
```

## Critérios

| Código          | Rótulo no Parsifal                          |
|-----------------|---------------------------------------------|
| `secondary-se`  | Estudo secundário em Engenharia de Software |
| `duplicate`     | Duplicado ou versão anterior                |
| `lang`          | Não está em inglês                          |
| `short`         | Artigo resumido (4 páginas)                 |
| `incomplete`    | Não é artigo completo                       |
| `protocol`      | Protocolo ou revisão não concluída          |
| `not-secondary` | Não é um estudo secundário                  |
| `not-se`        | Não é um tópico da engenharia de software   |

Quando mais de um critério de exclusão se aplica, vale o primeiro da lista em
`config.json` (na ordem da tabela). Combine essa ordem com a dupla para que as
discordâncias reflitam decisões, não convenções. `duplicate`, `incomplete` e
`protocol` foram acrescentados durante a triagem e cadastrados no protocolo do
Parsifal.

- `short` vale só pela contagem de páginas (4 ou menos);
- `incomplete` cobre pôster, resumo estendido, artigo de simpósio de doutorado,
  keynote, resumo de painel ou de workshop, editorial e prefácio, de qualquer
  tamanho;
- `protocol` cobre protocolo ou desenho de revisão ainda não executada e
  resultados preliminares sem síntese.

## Estrutura

- `cmd/triagem`: CLI (comandos e configuração).
- `internal/reviewer`: protocolo de revisão comum: ficha com perguntas e leitura
  da resposta em JSON.
- `internal/screening`: artigo, critérios, veredictos, ficha, leitura da resposta,
  amostragem e exportação.
- `internal/screening/concordance`: pareamento com a planilha da dupla, kappa de
  Cohen e as tabelas de comparação e divergências.
- `internal/spreadsheet`: leitura do `.xlsx` (zip + XML) como iterador de linhas.
- `internal/audit`: sinais determinísticos (regex e metadados), índice de
  duplicados e conflitos com os veredictos.
- `internal/decisionstore`: persistência das decisões em JSON.
- `planilhas`: planilha completa e o recorte `João-articles.xlsx` (linhas 3253 a 3900).

Planilhas, decisões e as saídas em `saida/` ficam fora do repositório; os dados
versionados estão em `../dados`.

```bash
go test -race ./... && go vet ./... && golangci-lint run ./...
```
