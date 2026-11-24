# 01-triagem

Decisões de triagem (aceito ou rejeitado, com critério e justificativa) das sete duplas, a lista consolidada de aceitos e as análises por dupla e por critério.

## Arquivos

| Pasta | Arquivo | O que é | Origem |
|---|---|---|---|
| `fontes/` | `NN_dupla.csv` | Decisões da dupla `NN`: `row`, `parsifal_id`, `title`, `doi`, `status`, `exclusion_criterion`, `justification`, `original_status`, `original_criterion`. | Aba de triagem da planilha de cada dupla, extraída com `./bin/dados extrair`. |
| `fontes/` | `01_elienaide_diones_consenso.csv` | Decisões da rodada de consenso da dupla 01 (143 linhas). | Planilha da dupla 01. |
| `fontes/` | `01_elienaide_diones_pendentes.csv`, `02_aide_matheus_thiago_pendentes.csv` | Linhas que a dupla deixou sem decisão (143 e 120 linhas). | Planilhas das duplas 01 e 02. |
| `fontes/` | `02_aide_matheus_thiago_conflitos.csv` | Linhas em que o Parsifal e a planilha da dupla 02 têm status diferentes (52 linhas). | Comparação entre o Parsifal e a planilha. |
| `fontes/` | `*_envio_parsifal.csv`, `*_previa_parsifal.csv` | Relatórios de envio ao Parsifal (`line`, `article_id`, `title`, `result`, `before`, `after`, `error`). Só servem para recuperar o `parsifal_id` pelo título. | Relatórios dos envios. |
| `fontes/` | `03_giovanna_michelle_aceitos.csv`, `04_douglas_thiago_aceitos.csv`, `06_eliseu_jeanderson_aceitos.csv`, `07_jaime_lucas_aceitos.csv`, `01_elienaide_diones_aceitos.csv` | Aba de aceitos da planilha de cada dupla. | Planilhas das duplas. |
| `fontes/` | `05_daniel_joao_escolhas.csv` | Escolhas da dupla 05 com os metadados completos dos 650 artigos. | Planilha da dupla 05. |
| `fontes/` | `aceitos_consolidados.csv` | Lista consolidada de aceitos: `title`, `abstract`, `doi`, `url`, `equipe` (1603 linhas). | Lista consolidada das equipes. |
| `normalizado/` | `triagem.csv` | Todas as decisões das sete duplas (4383 linhas). | `./bin/dados normalizar` |
| `normalizado/` | `pendencias.csv` | Linhas sem decisão final (172 linhas). | `./bin/dados normalizar` |
| `normalizado/` | `aceitos.csv` | Lista consolidada com o DOI normalizado e a dupla (1603 linhas). | `./bin/dados normalizar` |
| `analises/` | `por_dupla.csv`, `por_criterio.csv`, `aceitos_por_dupla.csv` | Contagens por dupla e por critério de exclusão. | `./bin/dados analisar` |
| `analises/` | `05_daniel_joao_comparacao.csv`, `05_daniel_joao_divergencias.csv` | Comparação linha a linha das duas triagens da dupla 05 e só as divergências (650 e 87 linhas). | Cabeçalhos em `snake_case` com o revisor `joao`; os valores são os entregues e os arquivos não são regerados. |

A dupla 01 tem 649 linhas porque a primeira das 650 linhas da planilha é o cabeçalho. A dupla 02 tem 656 linhas de origem: 484 decididas, 120 pendentes e 52 conflitos. A lista consolidada tem 2220 linhas na planilha, das quais 1603 são dados e 617 são linhas vazias só com formatação.

As duplas seguem o registro de `triagem/cmd/dados/internal/duplas`: 01 Elienaide e Diones, 02 Aidê, Matheus e Thiago, 03 Giovanna e Michelle, 04 Douglas e Thiago, 05 Daniel e João, 06 Eliseu e Jeanderson, 07 Jaime e Lucas.

As duplas 02 e 05 não têm aba de aceitos na planilha: por isso não há `02_*_aceitos.csv` nem `05_*_aceitos.csv`, e a lista consolidada não tem artigos dessas duas duplas. Na lista consolidada a coluna `equipe` tem cinco nomes (`Diones_Elienaide` 429, `Thiago & Douglas` 427, `Giovanna & Michelle` 364, `Jeanderson_Eliseu` 262 e `Equipe_Desconhecida1` 121); o último foi associado à dupla 07, a única que ainda não tinha lista.

## Colunas de `normalizado/triagem.csv`

`dupla`, `linha` (linha da planilha), `parsifal_id`, `doi`, `titulo`, `status` (`Accepted` ou `Rejected`), `criterio`, `justificativa`, `status_original` e `criterio_original` (o texto da planilha antes da padronização; na dupla 01 guarda o desacordo `Diones=... / Elienaide=...`).

## Regras de normalização e de consenso

- Cada dupla é lida de `NN_dupla.csv`; se existir `NN_dupla_consenso.csv`, suas linhas entram como decisões a mais. Uma mesma linha decidida duas vezes interrompe a geração.
- O status só pode ser `Accepted` ou `Rejected`; qualquer outro valor interrompe a geração.
- O `parsifal_id` vem da própria planilha; quando falta, é recuperado pelos relatórios de envio ao Parsifal, comparando só letras e números do título (se dois títulos iguais têm ids diferentes, o id fica vazio).
- DOI sem prefixo e em minúsculas; título e justificativa com os espaços repetidos reduzidos a um.
- As linhas de cada dupla saem na ordem da linha da planilha.

## Regra de `pendencias.csv`

- Tipo `pendente`: cada linha de `*_pendentes.csv` que não recebeu decisão em `NN_dupla.csv` nem no consenso. O detalhe é o motivo registrado ou `sem decisão registrada`. As 143 pendências da dupla 01 foram todas decididas no consenso e por isso não aparecem; as 120 da dupla 02 continuam abertas.
- Tipo `conflito`: toda linha de `*_conflitos.csv`, com o detalhe `parsifal: <status>; planilha: <status>` (52 linhas, todas da dupla 02).
- As 172 pendências são, portanto, 120 pendentes e 52 conflitos da dupla 02.

## Números principais

| Dupla | Linhas | Aceitos | Rejeitados | % aceitos |
|---|---:|---:|---:|---:|
| Elienaide e Diones | 649 | 570 | 79 | 87.8% |
| Aidê, Matheus e Thiago | 484 | 110 | 374 | 22.7% |
| Giovanna e Michelle | 650 | 364 | 286 | 56.0% |
| Douglas e Thiago | 650 | 427 | 223 | 65.7% |
| Daniel e João | 650 | 101 | 549 | 15.5% |
| Eliseu e Jeanderson | 650 | 262 | 388 | 40.3% |
| Jaime e Lucas | 650 | 121 | 529 | 18.6% |
| Total | 4383 | 1955 | 2428 | 44.6% |

| Dupla | Aceitos na triagem | Aceitos na lista consolidada |
|---|---:|---:|
| Elienaide e Diones | 570 | 429 |
| Aidê, Matheus e Thiago | 110 | 0 |
| Giovanna e Michelle | 364 | 364 |
| Douglas e Thiago | 427 | 427 |
| Daniel e João | 101 | 0 |
| Eliseu e Jeanderson | 262 | 262 |
| Jaime e Lucas | 121 | 121 |
| Total | 1955 | 1603 |

A diferença entre as duas colunas vem das duplas 02 e 05, sem aba de aceitos, e da dupla 01, em que a lista consolidada tem 429 dos 570 aceitos: os outros 141 são os aceitos da rodada de consenso.

Rejeições por critério de exclusão e dupla:

| Critério | 01 | 02 | 03 | 04 | 05 | 06 | 07 | Total |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Não é um estudo secundário | 2 | 327 | 144 | 212 | 445 | 93 | 319 | 1542 |
| Não é um tópico da engenharia de software | 9 | 47 | 75 | 9 | 86 | 278 | 194 | 698 |
| Artigo resumido (4 páginas) | 67 | 0 | 2 | 0 | 3 | 17 | 12 | 101 |
| (sem critério) | 0 | 0 | 64 | 0 | 0 | 0 | 4 | 68 |
| Não é artigo completo | 0 | 0 | 0 | 0 | 10 | 0 | 0 | 10 |
| Não está em inglês | 1 | 0 | 1 | 2 | 1 | 0 | 0 | 5 |
| Protocolo ou revisão não concluída | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 4 |

`(sem critério)` conta as rejeições em que a planilha não registrou o critério.

## Como gerar de novo

A partir da pasta `triagem/`:

```sh
go build -o bin/dados ./cmd/dados
./bin/dados normalizar -dados ../dados --apply
./bin/dados analisar -dados ../dados --apply
```

Os arquivos de `fontes/` saem das planilhas com, por exemplo, `./bin/dados extrair -xlsx PLANILHA.xlsx -out ../dados/01-triagem/fontes -sheets "ABA" -names "ABA=arquivo" --apply`. Sem `--apply` só o plano é mostrado.
