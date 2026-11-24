# 02-categorizacao-swebok

Classificação dos artigos aceitos nas 18 áreas de conhecimento (KAs) do SWEBOK v4, a tabela normalizada com os 1821 artigos e as análises usadas no relatório.

## Arquivos

| Pasta | Arquivo | O que é | Origem |
|---|---|---|---|
| `fontes/` | `consolidado.csv` | Lista mestre de 1821 artigos com dupla, tipo, DOI, KA principal, KA secundária, situação, comentário e segunda classificação. | Aba `Consolidado` da planilha consolidada. |
| `fontes/` | `05_daniel_joao.csv` | Categorização da dupla 05 (260 artigos), com a decisão e a KA de cada revisor e a comparação entre eles. | Planilha da dupla 05. |
| `normalizado/` | `categorizacao.csv` | `consolidado.csv` com colunas simples e valores padronizados (1821 linhas). | `./bin/dados normalizar` |
| `analises/` | `resumo_ka.csv`, `resumo_duplas.csv` | Aba `Resumo` da planilha. | `./bin/dados analisar` |
| `analises/` | `analise_1_indicadores.csv` a `analise_6_situacao.csv` (e `analise_4_anos.csv`) | Seções 1 a 6 da aba `Análises`. | `./bin/dados analisar` |
| `analises/` | `evolucao_ka_ano.csv`, `evolucao_participacao.csv`, `evolucao_tendencia.csv` | Seções 1 a 3 da aba `Evolução por Ano`. | `./bin/dados analisar` |
| `analises/` | `funil.csv` | Do total da busca até os artigos com KA principal. | `./bin/dados analisar` |

## Colunas de `normalizado/categorizacao.csv`

`id`, `dupla_numero`, `dupla`, `titulo`, `ano`, `tipo_documento`, `doi`, `url`, `ka_principal`, `ka_secundaria`, `situacao`, `comentario`, `segunda_dupla`, `segunda_ka`, `segunda_bate`.

## Regras de normalização

- `id` e `ano` viram números inteiros (`1.0` vira `1`); um valor que não seja inteiro interrompe a geração.
- A dupla vira o número e o nome do registro de duplas; `Nenhuma...` e o campo vazio ficam em branco (o ID 781 não tem dupla).
- As KAs são escritas como `NN - Nome` do catálogo do SWEBOK v4; `Fora do escopo da Engenharia de Software` e o campo vazio são mantidos como estão. Uma KA que o catálogo não reconhece interrompe a geração.
- A segunda classificação (`Dupla: KA`) é separada em `segunda_dupla` e `segunda_ka`; `segunda_bate` guarda `Sim` ou `Não`.
- DOI sem prefixo e em minúsculas; título com os espaços repetidos reduzidos a um.

## Pendências e fontes de cada dupla

- As duplas 02 e 05 não têm aba de aceitos na planilha (ver `01-triagem/README.md`); os artigos delas entram aqui pela faixa de IDs da lista mestre.
- Na dupla 05, 196 artigos foram decididos só com título e resumo: 189 aparecem como `título e resumo` e 7 como `título e resumo, decisão assumida`, decisões que o João assumiu a partir do título e do resumo.
- Em `fontes/05_daniel_joao.csv`, a coluna `joao_evidencia` diz em que o João se baseou: `título e resumo` (189 artigos), `artigo completo` (64) e `título e resumo, decisão assumida` (7). A coluna `daniel_observacao` tem `Revisado` em 245 linhas.
- Jaime e Lucas: a planilha tem só os 121 artigos aceitos, sem ID; foram casados com a lista mestre pelo título. Só 16 caem na faixa da própria dupla, 94 caem em artigos de outras duplas (viram a segunda classificação) e 11 em artigos sem classificação.
- Aidê, Matheus e Thiago e Giovanna e Michelle numeravam pela linha do Excel (ID + 1); os IDs foram corrigidos para o ID real. Por isso o ID 261 tem duas classificações (vale a da dupla 01) e o ID 781 ficou sem dupla.

## Números principais

Artigos por KA:

| KA | Principal | Secundária | Total |
|---|---:|---:|---:|
| 01 - Software Requirements | 172 | 10 | 182 |
| 02 - Software Architecture | 95 | 12 | 107 |
| 03 - Software Design | 46 | 27 | 73 |
| 04 - Software Construction | 39 | 16 | 55 |
| 05 - Software Testing | 74 | 12 | 86 |
| 06 - Software Engineering Operations | 45 | 16 | 61 |
| 07 - Software Maintenance | 80 | 21 | 101 |
| 08 - Software Configuration Management | 6 | 4 | 10 |
| 09 - Software Engineering Management | 88 | 25 | 113 |
| 10 - Software Engineering Process | 127 | 30 | 157 |
| 11 - Software Engineering Models and Methods | 113 | 28 | 141 |
| 12 - Software Quality | 102 | 43 | 145 |
| 13 - Software Security | 82 | 10 | 92 |
| 14 - Software Engineering Professional Practice | 177 | 30 | 207 |
| 15 - Software Engineering Economics | 19 | 12 | 31 |
| 16 - Computing Foundations | 68 | 70 | 138 |
| 17 - Mathematical Foundations | 0 | 1 | 1 |
| 18 - Engineering Foundations | 51 | 21 | 72 |
| Fora do escopo da Engenharia de Software | 20 |  | 20 |
| Sem KA principal (pendente / não classificado / sem dados) | 417 |  | 417 |
| Total de artigos | 1821 |  |  |

Artigos por faixa de dupla:

| Dupla | Na faixa | Com KA principal | Sem KA principal | % concluído |
|---|---:|---:|---:|---:|
| Elienaide e Diones | 261 | 252 | 9 | 96.6% |
| Aidê, Matheus e Thiago | 259 | 259 | 0 | 100.0% |
| Giovanna e Michelle | 260 | 216 | 44 | 83.1% |
| Douglas e Thiago | 260 | 257 | 3 | 98.8% |
| Daniel e João | 260 | 251 | 9 | 96.5% |
| Eliseu e Jeanderson | 260 | 153 | 107 | 58.8% |
| Jaime e Lucas | 260 | 16 | 244 | 6.2% |
| Nenhuma (ID sem dupla) | 1 | 0 | 1 | 0.0% |
| Total | 1821 | 1404 | 417 | 77.1% |

As sete faixas somam 1820 artigos; o ID 781 não pertence a nenhuma dupla e aparece na linha `Nenhuma (ID sem dupla)`.

Situação de cada artigo:

| Situação | Artigos | % da base |
|---|---:|---:|
| Consenso da dupla | 663 | 36.4% |
| Concordância direta | 584 | 32.1% |
| Classificado pela dupla | 148 | 8.1% |
| Classificado pela dupla 07 (só accepted) | 16 | 0.9% |
| Classificado pela dupla 07 (fora da faixa) | 11 | 0.6% |
| PENDENTE - sem consenso | 44 | 2.4% |
| Não classificado | 107 | 5.9% |
| Fora da planilha da dupla (não accepted) | 244 | 13.4% |
| Sem dados na planilha da dupla | 4 | 0.2% |
| Total | 1821 | 100.0% |

As pendências abertas são 399: 44 sem consenso, 107 não classificados, 244 fora da planilha de Jaime e Lucas e 4 sem dados.

Concordância entre Jaime e Lucas e a dupla da faixa (94 artigos comparados):

| Comparação | Artigos | % comparado |
|---|---:|---:|
| Mesma KA principal | 76 | 80.9% |
| KA principal diferente | 18 | 19.1% |
| Total comparado | 94 | 100.0% |

Tipo de documento:

| Grupo | Artigos |
|---|---:|
| Artigo de periódico | 483 |
| Trabalho de conferência | 564 |
| Revisão / survey | 224 |
| Capítulo de livro | 28 |
| Outros (anais, editorial, errata, retratado e tipos novos) | 8 |
| Não informado (em branco) | 514 |
| Total | 1821 |

Os 514 artigos sem tipo vieram assim das fontes. O tipo original é agrupado assim: `Conference paper` é trabalho de conferência; `Article`, `Original Article`, `Regular Paper`, `Research`, `Original Research`, `Regular Contribution`, `Special Section Paper`, `Special Issue Paper`, `Theme Section Paper`, `Regular Article`, `Research Paper`, `Special Issue Article` e `General` são artigo de periódico; `Review`, `Review Paper`, `Review Article`, `Overview Paper` e `Survey` são revisão ou survey; `Book chapter` e `Chapter` são capítulo de livro; qualquer outro tipo preenchido vai para `Outros`.

Funil da busca até a categorização:

| Etapa | Descrição | Quantidade |
|---|---|---:|
| busca | Entradas em acm | 509 |
| busca | Entradas em ieee | 493 |
| busca | Entradas em scopus | 1961 |
| busca | Entradas em springer | 2327 |
| busca | Entradas nas quatro bases | 5290 |
| busca | DOIs únicos | 4293 |
| busca | Títulos únicos | 4552 |
| triagem | Linhas triadas pela dupla Elienaide e Diones | 649 |
| triagem | Linhas triadas pela dupla Aidê, Matheus e Thiago | 484 |
| triagem | Linhas triadas pela dupla Giovanna e Michelle | 650 |
| triagem | Linhas triadas pela dupla Douglas e Thiago | 650 |
| triagem | Linhas triadas pela dupla Daniel e João | 650 |
| triagem | Linhas triadas pela dupla Eliseu e Jeanderson | 650 |
| triagem | Linhas triadas pela dupla Jaime e Lucas | 650 |
| triagem | Linhas triadas pelas sete duplas | 4383 |
| triagem | Aceitos na triagem | 1955 |
| triagem | Aceitos na lista consolidada | 1603 |
| categorizacao | Artigos categorizados | 1821 |
| categorizacao | Com KA principal | 1404 |

A lista mestre de 1821 artigos veio do arquivo de Eliseu e Jeanderson (nota da aba `Resumo`) e não coincide com a contagem de aceitos da triagem; a passagem de uma etapa à outra não é reconstruída a partir dos dados deste repositório.

Tendência 2015-2025 da participação de cada KA entre os artigos com KA principal do ano (2026 é ano parcial e fica de fora):

| KA | Artigos 2015-2025 | % 2015-2019 | % 2021-2025 | Variação (p.p.) | Inclinação (p.p./ano) | Ano de pico | Tendência |
|---|---:|---:|---:|---:|---:|---:|---|
| 01 - Software Requirements | 171 | 16.1% | 10.4% | -5.71 | -1.06 | 2018 | Indício de queda (só 1 teste) |
| 02 - Software Architecture | 94 | 7.4% | 6.1% | -1.30 | 0.01 | 2019 | Estável |
| 03 - Software Design | 45 | 3.5% | 3.1% | -0.39 | -0.09 | 2019 | Estável |
| 04 - Software Construction | 38 | 1.4% | 3.4% | 2.02 | 0.36 | 2025 | ▲ Crescente |
| 05 - Software Testing | 74 | 6.2% | 5.1% | -1.08 | -0.20 | 2019 | Estável |
| 06 - Software Engineering Operations | 45 | 1.7% | 4.1% | 2.31 | 0.43 | 2024 | ▲ Crescente |
| 07 - Software Maintenance | 80 | 5.6% | 5.9% | 0.31 | -0.13 | 2023 | Estável |
| 08 - Software Configuration Management | 6 | 0.2% | 0.7% | 0.48 | 0.04 | 2021 | Poucos artigos |
| 09 - Software Engineering Management | 87 | 6.0% | 5.9% | -0.07 | 0.00 | 2020 | Estável |
| 10 - Software Engineering Process | 127 | 13.4% | 5.9% | -7.45 | -1.29 | 2018 | ▼ Decrescente |
| 11 - Software Engineering Models and Methods | 113 | 7.6% | 8.0% | 0.40 | 0.06 | 2019 | Estável |
| 12 - Software Quality | 102 | 6.2% | 7.2% | 0.95 | 0.19 | 2020 | Estável |
| 13 - Software Security | 81 | 3.7% | 7.4% | 3.74 | 0.70 | 2025 | ▲ Crescente |
| 14 - Software Engineering Professional Practice | 177 | 12.6% | 13.6% | 1.03 | 0.20 | 2024 | Estável |
| 15 - Software Engineering Economics | 19 | 2.5% | 0.5% | -1.98 | -0.21 | 2017 | Estável |
| 16 - Computing Foundations | 67 | 1.0% | 7.7% | 6.73 | 0.99 | 2025 | ▲ Crescente |
| 17 - Mathematical Foundations | 0 | 0.0% | 0.0% | 0.00 | 0.00 | sem pico | Poucos artigos |
| 18 - Engineering Foundations | 51 | 4.3% | 2.7% | -1.57 | -0.35 | 2020 | Estável |
| Fora do escopo da Engenharia de Software | 20 | 0.6% | 2.2% | 1.58 | 0.34 | 2025 | Indício de alta (só 1 teste) |

`evolucao_tendencia.csv` traz ainda `p_regressao`, `s_mann_kendall` e `p_mann_kendall`. A tendência é `▲ Crescente` ou `▼ Decrescente` quando a regressão linear e o teste de Mann-Kendall dão p < 0,05, `Indício` quando só um dos dois dá, `Poucos artigos` abaixo de 10 artigos no período e `Estável` nos demais casos.

## Como gerar de novo

A partir da pasta `triagem/`:

```sh
go build -o bin/dados ./cmd/dados
./bin/dados normalizar -dados ../dados --apply
./bin/dados analisar -dados ../dados --apply
```

Na seção 3 da aba `Análises` a planilha manteve valores digitados desatualizados: a linha da dupla 02 com 260, 257 e 3 e o total com 1402 e 419. A aba `Resumo`, a aba `Consolidado` e o indicador mostram 259, 259 e 0 e 1404 e 417, e os arquivos gerados seguem estes.

A coluna de ranking "ganhou/perdeu espaço" e as colunas auxiliares dos gráficos da aba `Evolução por Ano` não são reproduzidas.
