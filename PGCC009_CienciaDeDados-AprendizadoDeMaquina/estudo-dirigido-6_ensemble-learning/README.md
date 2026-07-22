# Estudo Dirigido 6 - Avaliação e Ensemble Learning

## Lista de Leitura

1. [Avaliação multiclasse e multirótulo (Seção 3.4.2.1)](https://scikit-learn.org/stable/modules/model_evaluation.html)
2. [Avaliação Multiclass (até Seção 1.12.1.3)](https://scikit-learn.org/stable/modules/multiclass.html)
3. [Relatório de classificação (`classification_report`)](https://scikit-learn.org/stable/modules/generated/sklearn.metrics.classification_report.html#sklearn.metrics.classification_report)
4. [Curva ROC](https://scikit-learn.org/stable/auto_examples/model_selection/plot_roc.html)
5. [Precision, recall and F-measure (até 3.4.2.9.2)](https://scikit-learn.org/stable/modules/model_evaluation.html#precision-recall-and-f-measures)
6. Ensemble methods
    - [Votação](https://scikit-learn.org/stable/modules/ensemble.html#voting-classifier)
    - [Bagging](https://scikit-learn.org/stable/modules/ensemble.html#bagging-meta-estimator)
    - [AdaBoost](https://scikit-learn.org/stable/modules/ensemble.html#adaboost)
    - [Random Forests](https://scikit-learn.org/stable/modules/ensemble.html#random-forests-and-other-randomized-tree-ensembles)
    - [Stacking](https://scikit-learn.org/stable/modules/ensemble.html#stacked-generalization)

---

## Atividade

Considerando o dataset anexo (`drug_consumption.csv`), escolha uma das variáveis que indicam
consumo de drogas (`Alcohol`, `Amphet`, `Amyl`, `Benzos`, `Caff`, `Cannabis`, `Choc`, `Coke`,
`Crack`, `Ecstasy`, `Heroin`, `Ketamine`, `Legalh`, `LSD`, `Meth`, `Mushrooms`, `Nicotine`,
`Semer`, `VSA`) e implemente um classificador multiclasse. As variáveis base estão codificadas
numericamente.

Implemente um comparativo de eficácia de dois algoritmos classificadores básicos e dois
métodos baseados em *ensemble learning*. Utilize medidas e protocolos de avaliação adequados.

---

## Sobre o Dataset

O banco de dados contém registros de 1 885 entrevistados. Para cada entrevistado, 12
atributos são conhecidos (dados demográficos e traços de personalidade, já codificados
numericamente/padronizados por z-score):

| Atributo                                             | Descrição                                           |
|------------------------------------------------------|-----------------------------------------------------|
| `Age`, `Gender`, `Education`, `Country`, `Ethnicity` | Dados demográficos                                  |
| `Nscore`, `Escore`, `Oscore`, `Ascore`, `Cscore`     | Traços de personalidade (NEO-FFI)                   |
| `Impulsive`, `SS`                                    | Impulsividade (BIS-11) e busca de sensações (ImpSS) |

Os participantes também foram questionados sobre o uso de 18 drogas legais e ilegais e uma
droga fictícia (`Semer`, "Semeron") introduzida para identificar respostas não confiáveis. O
banco de dados suporta, portanto, 18 problemas de classificação (um por droga). Cada
variável de droga contém sete classes:

| Rótulo | Significado                 |
|--------|-----------------------------|
| CL0    | Nunca usado                 |
| CL1    | Usado há mais de uma década |
| CL2    | Usado na última década      |
| CL3    | Usado no último ano         |
| CL4    | Usado no último mês         |
| CL5    | Usado na última semana      |
| CL6    | Usado no último dia         |

---

## Obtendo os Dados

O arquivo `drug_consumption.csv` não está versionado neste repositório. Um gerador sintético está
disponível em `data_gen/` e produz dados com estrutura estatisticamente compatível com o original.

### Gerando o dataset

```bash
cd data_gen
go run ./cmd/csv_generator -n 1885 -output ../drug_consumption.csv
```

Compilar o binário para uso repetido:

```bash
cd data_gen
go build -o csv_generator ./cmd/csv_generator
./csv_generator -n 1885 -output ../drug_consumption.csv
```

### Flags

| Flag      | Padrão                 | Descrição                      |
|-----------|------------------------|--------------------------------|
| `-n`      | `1000`                 | Número de registros a gerar    |
| `-output` | `drug_consumption.csv` | Caminho do arquivo de saída    |
| `-seed`   | timestamp atual        | Semente para reprodutibilidade |

---

## Entrega

Notebook Python devidamente organizado, comentado e executado (`ensemble_learning.ipynb`).
