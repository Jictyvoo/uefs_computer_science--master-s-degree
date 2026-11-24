# Triagem

Triagem por título e resumo dos artigos das linhas 3251 a 3900 de
`planilhas/articles.xlsx` (exportação do Parsifal). O intervalo, os caminhos e os
critérios ficam em `config.json`; a única dependência externa é
`github.com/PuerkitoBio/goquery`, usada pelo envio ao Parsifal.

```bash
go build -o bin/triagem ./cmd/triagem
./bin/triagem pending                         # linhas ainda sem decisão
./bin/triagem show                            # ficha do próximo artigo pendente
./bin/triagem show -row 3300                  # ficha de um artigo específico
./bin/triagem screen -reviewer joao           # tela de triagem, artigo por artigo
./bin/triagem screen -reviewer revisor-b -- ./revisor-externo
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

## Tela de triagem e revisor externo

`screen` percorre as linhas sem decisão do papel escolhido (`-role`, padrão
`initial`) e grava cada veredicto com o nome de `-reviewer`. `-row N` limita a
sessão a uma linha. Os dois modos usam a mesma ficha e as mesmas perguntas:

- sem comando, a tela mostra os metadados, o resumo e os critérios e pergunta a
  decisão (aceito ou o critério de exclusão), a confiança e a justificativa; fim da
  entrada encerra a sessão e mantém o que já foi gravado;
- com um comando depois de `--`, cada ficha vai pela entrada padrão do comando,
  acompanhada do formato da resposta, e a saída precisa terminar com um objeto JSON
  com `decisao`, `confianca` e `justificativa`. `-timeout` limita cada execução
  (padrão 15 minutos). Comando que falha, estoura o tempo ou não devolve uma resposta
  válida deixa a linha pendente.

Várias sessões podem rodar ao mesmo tempo: cada linha fica travada
(`dados/decisoes/<linha>.lock`) enquanto está em revisão, e uma linha decidida por
outra sessão é pulada. Se uma sessão for morta sem liberar a trava, apague o
arquivo `.lock`. Ctrl-C, `SIGTERM` e `SIGHUP` encerram a sessão com código de saída
diferente de zero depois do resumo.

## Fluxo

1. Cada artigo recebe um veredicto inicial pela tela de triagem ou por `record`
   (status, critério, confiança e justificativa).
2. Uma segunda passada, com critérios mais estritos, reavalia os veredictos de
   confiança média e todos os aceitos e grava o resultado com `-role revision`,
   sem apagar o veredicto anterior.
3. `audit` cruza cada veredicto com sinais determinísticos extraídos dos metadados
   (contagem de páginas, idioma por palavras funcionais, vocabulário de revisão e de
   método no título e resumo, protocolo, parte empírica, capítulo de livro, ensino,
   ausência de termos de ES) e grava `saida/auditoria.csv`. A saída lista as linhas
   com conflito ainda não resolvidas na validação, que voltam para uma revisão
   direcionada. `audit -apply` grava como `-role rule` as correções objetivas
   (duplicado na planilha inteira por DOI ou título, idioma, 4 páginas ou menos).
   Um conflito já reavaliado é marcado com `record -resolves <conflito>` e deixa de
   aparecer na fila, mas continua em `auditoria.csv` (coluna `issues`).
4. `review` lista as dúvidas (confiança baixa) e sorteia uma amostra reprodutível
   (`-sample 8 -seed 1`) para validação, metade com aceitos.
5. A validação é gravada sem apagar o veredicto anterior, pela tela
   (`screen -role validation`) ou por `record`:
   ```bash
   ./bin/triagem record -row 3326 -role validation -status rejected -criterion not-se \
     -reviewer joao -rationale "Foco em computacao quantica, nao em ES."
   ```
6. `compare -partner ../caminho/planilha-da-dupla.xlsx` cruza as decisões por DOI
   (ou título) com as colunas `status` e `Critério de exclusão` da planilha da dupla
   e imprime a concordância de status e o kappa de Cohen. Rótulos diferentes usados
   pela dupla são mapeados pelos `aliases` de cada critério, e os nomes em
   `reviewers` (`own` e `partner`) identificam cada lado nas colunas.
   `saida/comparacao.csv` segue a aba de comparação da planilha de triagem em dupla:
   status e critério de cada revisor, concordância de status e de critério,
   situação (`OK`, `Consenso feito`, `Precisa consenso` ou `Aguardando` quando a
   dupla não classificou o artigo) e status, critério e justificativa do consenso.
   `saida/divergencias.csv` lista só os artigos em que a dupla discordou do status
   ou do critério: linha, id no Parsifal, DOI, título, veredicto pré-consenso de
   cada lado e veredicto final.
7. A proposta de consenso é gravada com `-role proposal`, que não altera o
   veredicto final. O consenso acordado é registrado com `-role consensus`; o
   registro pré-consenso (inicial, revisão, regra e validação) permanece no arquivo
   da linha.
8. `export` gera:
   - `saida/triagem.csv`: veredictos inicial, de revisão, de validação, de consenso,
     pré-consenso e final;
   - `saida/escolhas.csv`: decisão final de cada artigo com os metadados da planilha
     (título, autores, ano, veículo, editora, páginas, DOI, URL, palavras-chave e
     resumo), o id do artigo no Parsifal, o critério de exclusão e a justificativa;
   - `saida/colunas_status_criterio.tsv`: 650 linhas com status, critério e comentário
     finais, no formato das colunas Y:AA da planilha a partir da linha 3251.
   O comentário é a justificativa registrada no Parsifal, ajustável com
   `comment -row N -text "..."` ou `record -comment`.

As decisões ficam em `dados/decisoes/<linha>.json`, uma por artigo, com o id do
artigo no Parsifal (`parsifal_id`) e escrita atômica para permitir várias sessões
em paralelo. A precedência é consenso, depois validação, depois regra, depois
revisão, depois o veredicto inicial; a proposta fica fora dessa cadeia. Um arquivo
com chaves que esta versão não conhece é recusado com erro e não é reescrito.

Regras firmadas na validação e incorporadas aos critérios:

- survey ou revisão (periódico ou conferência) cuja contribuição inteira é
  sintetizar a literatura de um tema de ES conta como estudo secundário, mesmo sem
  método declarado;
- capítulo de livro com visão geral, protocolo de revisão, estudo misto (revisão e
  entrevistas ou estudo de caso com peso semelhante) e revisão que apenas apoia
  outra contribuição (proposta, tipificação, guia, framework) não são estudo
  secundário;
- ensino de programação ou de computação em geral, IA/ML (inclusive Green AI),
  sistemas de informação, BPM, IHC/UX, governança de TI e adoção organizacional de
  tecnologia, e governança, saúde ou negócio de ecossistemas de software não são
  engenharia de software; desenvolvimento low-code é.

## Envio ao Parsifal

`cmd/parsifal` grava status, critério e comentário dos artigos de uma revisão do
Parsifal a partir de um CSV, sem precisar do id de cada artigo. A ferramenta faz
login como no navegador e envia o mesmo formulário da tela de estudos.

```bash
go build -o bin/parsifal ./cmd/parsifal
export PARSIFAL_USERNAME="usuario-ou-email" PARSIFAL_PASSWORD="senha"
./bin/parsifal -review https://parsif.al/<dono>/<revisao>/ -csv saida/escolhas.csv -report previa.csv
./bin/parsifal -review https://parsif.al/<dono>/<revisao>/ -csv saida/escolhas.csv -apply
```

- Sem `-apply` nada é gravado: a saída mostra cada mudança prevista
  (`would-update`) com o estado atual e o novo. Revise a prévia antes de aplicar.
- As credenciais vêm só do ambiente. Em vez de usuário e senha, `PARSIFAL_SESSIONID`
  aceita o cookie `sessionid` de uma sessão aberta no navegador.
- Cada linha é localizada pelo id do Parsifal, quando a coluna existe e está
  preenchida, ou pelo título sem diferença de caixa, acento e pontuação. Títulos
  repetidos são desempatados pelo DOI; cópias marcadas como duplicadas são
  ignoradas, exceto quando o status pedido é duplicado. Linha sem correspondência,
  ambígua ou repetida não altera nada.
- O status aceita `Accepted`, `Rejected`, `Duplicated` e `Unclassified` ou os
  equivalentes em português (`Aceito`, `Rejeitado`, `Duplicado`, `Não classificado`,
  também no feminino). O critério é o rótulo cadastrado no protocolo ou o seu id;
  vazio, mantém o critério atual quando compatível com o status, ou usa o único
  critério de inclusão para os aceitos. Comentário vazio preserva o existente.
- As colunas padrão são as de `saida/escolhas.csv`. Para outra planilha, informe os
  nomes das colunas (comparados sem diferença de caixa e acento); `-id-column ""`
  força a busca por título:
  ```bash
  ./bin/parsifal -review https://parsif.al/<dono>/<revisao>/ -csv triagem.csv -delimiter ";" \
    -id-column "" -title-column "Título" -doi-column "DOI" -status-column "Status final" \
    -criterion-column "Critério de exclusão final" -comment-column "Justificativa"
  ```
- O resumo final conta as linhas por resultado: `updated`, `would-update`,
  `unchanged`, `not-found`, `ambiguous`, `invalid` e `failed`. `-report` grava o
  resultado de cada linha (linha, id, título, antes, depois e erro) em CSV.
- Cada linha custa uma ou duas requisições; 650 linhas levam cerca de dois minutos.

## Categorização SWEBOK v4

`cmd/swebok` classifica os artigos aceitos de uma planilha de consenso nas 18 áreas
de conhecimento (KA) do SWEBOK v4, com uma KA principal e, quando houver, uma
secundária. A planilha é a exportação do Parsifal acrescida das colunas
`Categoria SWEBOK v4 (KA principal)`, `Categoria SWEBOK v4 (KA secundária)` e
`Observação da categorização`.

```bash
go build -o bin/swebok ./cmd/swebok
./bin/swebok prepare -xlsx consenso.xlsx -pdfs ../artigos_baixados -out saida/swebok
./bin/swebok review -out saida/swebok -name revisor-a
./bin/swebok run -out saida/swebok -name revisor-b -parallel 6 -- ./revisor-externo
./bin/swebok collect -xlsx consenso.xlsx -out saida/swebok -name revisor-a
./bin/swebok compare -xlsx consenso.xlsx -out saida/swebok -runs revisor-a,revisor-b
./bin/swebok consolidate -xlsx consenso.xlsx -out saida/swebok -runs revisor-a,revisor-b \
  -own João -partner Daniel
```

- `prepare` localiza o PDF de cada artigo pelo DOI ou pelo início do título no nome
  do arquivo, extrai o texto com `pdftotext` (sem a seção de referências), pontua as
  KAs com as expressões regulares de `internal/swebok/catalog.json` e grava uma
  ficha por linha em `fichas/`. A ficha traz o escopo e os tópicos de cada KA, as
  regras de fronteira entre áreas, título, resumo, um trecho do texto completo e as
  KAs mais pontuadas como pista. `heuristica.csv` guarda as três primeiras. Fichas
  preparadas por uma versão anterior precisam de um novo `prepare`.
- `review` apresenta as fichas pendentes uma a uma no terminal e pergunta se o
  artigo é de engenharia de software, a KA principal, a secundária, a confiança e
  a justificativa. Resposta inconsistente (por exemplo, secundária igual à
  principal) é explicada e a mesma ficha é perguntada de novo.
- `run` envia cada ficha, com o formato da resposta, pela entrada padrão do comando
  após `--` e grava a resposta em `respostas/<nome>/`. Respostas válidas não são
  refeitas; rodar de novo repete só as que faltam ou falharam. `-timeout` limita
  cada execução. Sob `nohup`, `SIGHUP` não interrompe a execução.
- `collect` valida as respostas (JSON com a KA principal, secundária, confiança e
  justificativa) e grava `<nome>.csv`. Artigo fora da engenharia de software recebe
  a observação `Não é da Engenharia de software`.
- `compare` alinha planilha, heurística e revisores em `comparacao.csv` e grava em
  `concordancia.csv`, para cada par de fontes, a concordância da KA principal, quantas
  principais caem entre as KAs da referência e o kappa de Cohen.
- `consolidate` junta os dados completos de cada artigo, a situação do PDF e as
  respostas dos dois revisores em `categorizacao.csv`. O artigo é aprovado quando
  os dois concordam na KA principal com o artigo completo lido (a secundária entra
  quando também concorda), rejeitado quando ambos dizem que não é da engenharia de
  software (o resumo basta para rejeitar) e fica pendente quando divergem ou quando
  só houve resumo. `-own` e `-partner` recebem os nomes de exibição: as colunas usam
  o nome sem acento em minúsculas (`joao_*`, `comparacao_joao_daniel`) e os rótulos
  mantêm o nome como foi escrito. A categorização da planilha é comparada com essa
  decisão em `comparacao_<own>_<partner>`.

## Organização dos dados

`cmd/dados` monta a pasta `../dados`, organizada por etapa (`00-busca`,
`01-triagem` e `02-categorizacao-swebok`), cada uma com `fontes/`, `normalizado/`,
`analises/` e um `README.md`. Sem `--apply` os comandos só mostram o plano
(arquivos, linhas e o que seria gravado); `--apply` grava. `--apply` junto com
`--dry-run` é erro de uso.

```bash
go build -o bin/dados ./cmd/dados
./bin/dados extrair -xlsx planilha.xlsx -sheets Consolidado -names Consolidado=consolidado -out ../dados/02-categorizacao-swebok/fontes
./bin/dados normalizar -dados ../dados --apply
./bin/dados analisar -dados ../dados --apply
```

- `extrair` grava cada aba pedida de uma planilha `.xlsx` como CSV.
- `normalizar` lê as fontes de cada etapa (exportações BibTeX, decisões das duplas,
  lista de aceitos e categorização consolidada) e grava uma tabela por etapa em
  `normalizado/`, com as duplas na numeração oficial.
- `analisar` gera as tabelas de `analises/`: contagens por base, ano e tipo; triagem
  por dupla e critério; resumo, análises e evolução por ano da categorização
  SWEBOK; e o funil da busca até a categorização.

## Estrutura

- `cmd/triagem`: CLI (comandos, configuração e a sessão da tela de triagem).
- `cmd/parsifal`: envio de um CSV de decisões ao Parsifal.
- `cmd/swebok`: categorização SWEBOK v4 (preparo, revisão, execução, coleta,
  comparação e consolidação).
- `cmd/dados`: extração, normalização e análises dos dados por etapa.
- `internal/reviewer`: protocolo de revisão comum: ficha com perguntas, tela no
  terminal e comando externo (ficha pela entrada padrão, resposta em JSON).
- `internal/parsifal`: cliente HTTP do Parsifal (login, artigos, formulário e
  gravação), leitura do CSV e associação das linhas aos artigos da revisão.
- `internal/screening`: artigo, critérios, veredictos, ficha, leitura da resposta,
  amostragem e exportação.
- `internal/screening/concordance`: pareamento com a planilha da dupla, kappa de
  Cohen e as tabelas de comparação e divergências.
- `internal/spreadsheet`: leitura do `.xlsx` (zip + XML) como iterador de linhas ou
  por nome de aba.
- `internal/audit`: sinais determinísticos (regex e metadados), índice de
  duplicados e conflitos com os veredictos.
- `internal/decisionstore`: persistência das decisões em JSON e trava por linha.
- `internal/swebok`: catálogo das KAs do SWEBOK v4 com sinais em regex, pontuação,
  ficha, validação da resposta e concordância.
- `internal/fulltext`: associação dos PDFs aos artigos e extração do texto.
- `planilhas`: planilha completa e o recorte `João-articles.xlsx` (linhas 3253 a 3900).

Planilhas, decisões e as saídas em `saida/` ficam fora do repositório; os dados
versionados estão em `../dados`.

```bash
go test -race ./... && go vet ./... && golangci-lint run ./...
```
