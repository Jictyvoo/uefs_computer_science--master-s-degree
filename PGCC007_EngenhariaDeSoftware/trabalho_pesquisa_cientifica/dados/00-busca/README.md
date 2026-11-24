# 00-busca

Resultado bruto da busca nas quatro bases (ACM, IEEE, Scopus e Springer), a tabela normalizada com todas as entradas e as análises por base, ano e tipo.

## Arquivos

| Pasta | Arquivo | O que é | Origem |
|---|---|---|---|
| `fontes/` | `acm.bib`, `ieee.bib`, `scopus.bib`, `springer.bib` | Exportações BibTeX de cada base, sem alteração. | Exportação direta de cada base; movidas de `referencias/`. |
| `normalizado/` | `busca.csv` | Uma linha por entrada das quatro exportações (5290 linhas). | `./bin/dados normalizar` |
| `analises/` | `por_base.csv` | Entradas, DOIs e títulos únicos por base. | `./bin/dados analisar` |
| `analises/` | `por_ano.csv` | Entradas por ano de publicação e base. | `./bin/dados analisar` |
| `analises/` | `tipos_documento.csv` | Entradas por tipo BibTeX e base. | `./bin/dados analisar` |
| `analises/` | `doi_em_varias_bases.csv` | DOIs que aparecem em mais de uma base (674 DOIs). | `./bin/dados analisar` |

## Colunas de `normalizado/busca.csv`

`base`, `chave` (chave BibTeX), `tipo` (tipo da entrada em minúsculas), `titulo`, `doi`, `ano`, `veiculo`, `editora`.

## Regras de normalização

- A base é o nome do arquivo sem a extensão `.bib`; os arquivos são lidos em ordem alfabética e as entradas mantêm a ordem do arquivo.
- O DOI é escrito em minúsculas, sem espaços e sem os prefixos `https://doi.org/`, `http://doi.org/`, `https://dx.doi.org/`, `http://dx.doi.org/` e `doi:`.
- Título, veículo e editora perdem as chaves de proteção do BibTeX (`{` e `}`), trocam `\&` por `&` e têm os espaços repetidos reduzidos a um.
- O veículo é o campo `journal`; quando falta, vale o campo `booktitle`.
- O ano precisa ser um número inteiro ou ficar vazio; qualquer outro valor interrompe a geração.
- Os valores são copiados como estão; nenhuma entrada é removida ou unificada nesta etapa.

## Números principais

| Base | Entradas | Com DOI | Sem DOI | DOIs únicos | Títulos únicos |
|---|---:|---:|---:|---:|---:|
| acm | 509 | 492 | 17 | 492 | 508 |
| ieee | 493 | 474 | 19 | 474 | 493 |
| scopus | 1961 | 1694 | 267 | 1694 | 1939 |
| springer | 2327 | 2327 | 0 | 2327 | 2316 |
| Total | 5290 | 4987 | 303 | 4293 | 4552 |

Os DOIs únicos do total contam cada DOI uma vez entre as quatro bases (4293); a soma das linhas por base (4987) é maior porque 674 DOIs aparecem em mais de uma base. Os títulos únicos comparam só letras e números, sem maiúsculas.

| Ano | ACM | IEEE | Scopus | Springer | Total |
|---|---:|---:|---:|---:|---:|
| 2015 | 30 | 23 | 130 | 119 | 302 |
| 2016 | 31 | 30 | 149 | 112 | 322 |
| 2017 | 46 | 32 | 172 | 138 | 388 |
| 2018 | 56 | 36 | 180 | 146 | 418 |
| 2019 | 57 | 39 | 167 | 197 | 460 |
| 2020 | 46 | 50 | 206 | 232 | 534 |
| 2021 | 49 | 45 | 182 | 208 | 484 |
| 2022 | 46 | 59 | 164 | 242 | 511 |
| 2023 | 51 | 57 | 203 | 259 | 570 |
| 2024 | 53 | 63 | 190 | 326 | 632 |
| 2025 | 44 | 59 | 218 | 313 | 634 |
| 2026 | 0 | 0 | 0 | 35 | 35 |

| Tipo | ACM | IEEE | Scopus | Springer | Total |
|---|---:|---:|---:|---:|---:|
| inproceedings | 414 | 371 | 919 | 938 | 2642 |
| article | 95 | 121 | 869 | 1099 | 2184 |
| incollection | 0 | 1 | 28 | 290 | 319 |
| proceedings | 0 | 0 | 141 | 0 | 141 |
| book | 0 | 0 | 4 | 0 | 4 |

Entradas sem ano ou sem tipo aparecem nas análises como `sem ano` e `sem tipo`; nesta busca não há nenhuma.

## Como gerar de novo

A partir da pasta `triagem/`:

```sh
go build -o bin/dados ./cmd/dados
./bin/dados normalizar -dados ../dados --apply
./bin/dados analisar -dados ../dados --apply
```

Sem `--apply` (ou com `--dry-run`), o comando só mostra os arquivos e as contagens, e não escreve nada. Usar `--apply` e `--dry-run` juntos é erro de uso (código de saída 2).
