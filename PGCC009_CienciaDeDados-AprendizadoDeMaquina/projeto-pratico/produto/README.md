# Produto - Detecção de Phishing (PhiUSIIL Dataset)

## Visão Geral

Pipeline de notebooks para detecção de URLs de phishing usando o
[PhiUSIIL Phishing URL Dataset](https://archive.ics.uci.edu/dataset/967/phiusiil+phishing+url+dataset)
(~235 795 URLs, 56 atributos estruturais, classificação binária: `label=1` legítima / `label=0` phishing).

## Pipeline de Notebooks

| Notebook                            | Conteúdo                                                                                                                                                                              | Depende de                                                                                       | Gera                                              |
|-------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------|---------------------------------------------------|
| `00_helpers.ipynb`                  | Funções/classes compartilhadas: persistência, `evaluate_model`, `ComputeBackend`, os 3 protocolos de validação                                                                        | -                                                                                                | funções no namespace de quem faz `%run`           |
| `00_helpers_mlp.ipynb`              | `PhishingMLP`, `train_mlp`, `predict_mlp` (precisa de `00_helpers.ipynb` e PyTorch)                                                                                                   | `00_helpers.ipynb`                                                                               | idem                                              |
| `01_preparacao_dados.ipynb`         | EDA, tratamento de ausências, *frequency bucketing* do TLD, split treino/teste, normalização, seleção de features (correlação e ganho de informação, excluindo features quase-rótulo) | `00_helpers.ipynb`, dataset bruto                                                                | `local_data/prepared_data.pkl`                    |
| `02_modelos_individuais.ipynb`      | Regressão Logística, Naïve Bayes Gaussiano, Árvore de Decisão (`GridSearchCV`), k-NN (busca em subamostra de 30k, CV/holdout no treino completo)                                      | `00_helpers.ipynb`, `prepared_data.pkl`                                                          | `local_data/models_individuais.pkl`               |
| `03_modelos_ensemble_arvores.ipynb` | Random Forest (`GridSearchCV`), AdaBoost (`GridSearchCV`), XGBoost (GPU opcional via `ComputeBackend`)                                                                                | `00_helpers.ipynb`, `prepared_data.pkl`                                                          | `local_data/models_ensemble_arvores.pkl`          |
| `04a_modelos_voting.ipynb`          | Votação suave (LR + DT + RF + AdaBoost)                                                                                                                                               | `00_helpers.ipynb`, `prepared_data.pkl`, `models_individuais.pkl`, `models_ensemble_arvores.pkl` | `local_data/models_voting.pkl`                    |
| `04b_modelos_stacking.ipynb`        | Stacking (DT + RF + AdaBoost como base, LR como meta-modelo)                                                                                                                          | idem                                                                                             | `local_data/models_stacking.pkl`                  |
| `04c_modelos_mlp.ipynb`             | MLP em PyTorch (128-64-1, GPU opcional via `ComputeBackend`)                                                                                                                          | `00_helpers.ipynb`, `00_helpers_mlp.ipynb`, `prepared_data.pkl`                                  | `local_data/models_mlp.pkl` + `mlp_state_dict.pt` |
| `05_validacao_protocolos.ipynb`     | Consolida Holdout / K-Fold Estratificado / Bootstrap .632 para todos os 10 modelos                                                                                                    | `00_helpers.ipynb`, `00_helpers_mlp.ipynb`, todos os pickles acima                               | - (relatório final)                               |
| `06_analise_resultados.ipynb`       | Curvas ROC/PR, métricas por classe e macro/micro, comparação estatística, análise de erros, sensibilidade de features, sobreajuste e importância por permutação                       | `00_helpers.ipynb`, `00_helpers_mlp.ipynb`, todos os pickles acima                               | - (relatório final)                               |

Ordem de execução: `01`, `02`, `03`, `04a`, `04b`, `04c`, `05`, `06`, cada um rodado uma única vez.

### Duas formas de reaproveitamento, dois mecanismos diferentes

- Código compartilhado (funções/classes usadas por vários notebooks) vem de `00_helpers.ipynb` e
  `00_helpers_mlp.ipynb`, trazidos via
  [`%run outro_notebook.ipynb`](https://ipython.readthedocs.io/en/stable/interactive/magics.html#magic-run)
  no início de cada notebook. `%run` sempre reexecuta o notebook indicado, pois um kernel Jupyter não
  lê a memória de outro já em execução; como esses dois notebooks só definem funções/classes (nenhum
  treino), reexecutá-los é praticamente instantâneo.
- Valores já computados (modelos treinados, dicionários de métricas) viajam entre notebooks via
  pickle em `local_data/`, não via `%run`. Cada notebook de `01` a `04c` roda uma única vez e
  persiste seu resultado; os notebooks seguintes só leem esse pickle e não retreinam nada. É por
  isso que `04a`/`04b` carregam `models_individuais.pkl`/`models_ensemble_arvores.pkl` em vez de rodar
  `02`/`03` de novo, e `05` carrega os 5 pickles de modelo em vez de rodar `02` a `04c`.

> `%run 00_helpers.ipynb` exige o pacote `nbformat` no kernel usado para rodar os notebooks.

## Protocolos de Validação Experimental

Os protocolos são aplicados a todos os modelos:

1. Holdout: split único treino/teste (80/20, estratificado), definido em `01` e usado como
   avaliação final em `02` a `04c`, recomputado sem re-treinar em `05`.
2. K-Fold Estratificado (5 folds): usado durante o tuning de hiperparâmetros em `02` a `04c`;
   consolidado em `05`.
3. Bootstrap .632: $Acc(M) = \frac{1}{n}\sum_{i=1}^{n}(0{,}632 \cdot Acc_{oob,i} + 0{,}368 \cdot Acc_{dataset,i})$;
   calculado uma única vez em `05` (protocolo mais caro, refaz o treino $n$ vezes por modelo).

*Leave-one-out* não é usado por ser computacionalmente inviável com ~235 mil amostras.

## Métricas Reportadas

Acurácia, precisão/recall/F1 (macro e micro), matriz de confusão, Índice Kappa de Cohen, ROC-AUC,
PR-AUC e acurácia sensível a custo (o falso negativo, phishing não detectado, pesa 5× mais que o
falso positivo por padrão; escolha do produto, não uma regra do curso).

## Nota sobre os Scores Elevados

O dataset PhiUSIIL contém features derivadas de estatísticas do corpus rotulado
(`URLSimilarityIndex`, `TLDLegitimateProb`, `URLCharProb`) que atuam como indicadores quase diretos
da classe; `URLSimilarityIndex`, em particular, vale exatamente 100.0 para todas as URLs legítimas.
Essas três features são excluídas da seleção de características no notebook `01` (ver seções 2.2 e
4). Mesmo sem elas, os scores permanecem altos (~0,998), pois as features de conteúdo HTML também
são muito discriminativas; o artigo original do PhiUSIIL reporta ~99,7% de acurácia. A análise de
sensibilidade na seção 6 do notebook `06` quantifica isso, e a comparação entre modelos se dá nas
margens (falsos negativos, curvas, protocolos de validação).

## Avaliação e Análises (notebook `06`)

O notebook `06_analise_resultados.ipynb` fecha os itens de "Avaliação e análises" da proposta que
vão além das métricas escalares:

- Curvas ROC e Precision-Recall sobrepostas para os 10 modelos, com AUC/AP no rótulo.
- Relatório com médias macro e micro (no caso binário, a micro-média coincide com a acurácia).
- Comparação estatística entre os modelos: teste de Friedman (omnibus) sobre os F1-macro dos 5
  folds, seguido de Wilcoxon par a par com correção de Holm. Ressalva: com 5 folds o poder é baixo,
  então os p-valores são indicativos.
- Análise de erros: perfil dos falsos negativos (phishing não detectado) no espaço de atributos e
  sobreposição de erros entre os 10 modelos.
- Importância por permutação dos atributos nos 10 modelos, comparada ao ganho de informação
  calculado em `01`.

## Verificação de `00_helpers.ipynb`/`00_helpers_mlp.ipynb`

Cada helper notebook termina com uma célula de auto-verificação (`_run_self_check()`), que roda dados
sintéticos pelas funções principais e levanta `AssertionError` se algo quebrar. Ela executa toda vez
que o notebook é rodado (diretamente ou via `%run`).

## Como Executar

1. Baixe o dataset (ver `how_import_python.txt`) em `dataset/`.
2. Execute os notebooks na ordem `01`, `02`, `03`, `04a`, `04b`, `04c`, `05`, `06`. Cada um roda uma
   vez; não precisa reexecutar os anteriores ao rodar um notebook mais adiante na cadeia.
3. GPU é opcional: `ComputeBackend(prefer_gpu=True)` cai para CPU automaticamente se CUDA não
   estiver disponível.
4. `local_data/*.pkl` e `mlp_state_dict.pt` não são versionados (ver `.gitignore`) e são
   regenerados a cada execução completa do pipeline.
