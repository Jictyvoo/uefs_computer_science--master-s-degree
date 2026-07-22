# Estudo Dirigido 5 - Respostas

## 1. Validação Cruzada

Protocolos experimentais para estimar o poder de generalização de um classificador, evitando o
enviesamento otimista de avaliar sobre os mesmos dados usados no treino.

### 1.1 Holdout simples

```python
from sklearn.model_selection import train_test_split

X_train, X_test, y_train, y_test = train_test_split(
    X, y, test_size=0.3, random_state=42, stratify=y
)
```

### 1.2 K-Fold Cross-Validation

Particiona os dados em *k* folds; em cada iteração, *k*-1 folds treinam e 1 fold testa. Ao
final, a avaliação é a média (e o desvio) dos *k* resultados.

```python
from sklearn.model_selection import KFold, cross_val_score

kf = KFold(n_splits=5, shuffle=True, random_state=42)
scores = cross_val_score(clf, X, y, cv=kf, scoring='accuracy')
print(f'Acurácia média: {scores.mean():.3f} ± {scores.std():.3f}')
```

### 1.3 K-Fold Estratificado

Preserva a proporção de classes em cada fold, o que é essencial em datasets desbalanceados, onde um
fold poderia ficar sem exemplares de uma classe rara.

```python
from sklearn.model_selection import StratifiedKFold

skf = StratifiedKFold(n_splits=5, shuffle=True, random_state=42)
scores = cross_val_score(clf, X, y, cv=skf)
```

### 1.4 Leave-One-Out

Caso extremo do k-fold com *k = N* (uma amostra por fold de teste): maximiza o conjunto de
treino em cada iteração, ao custo de *N* treinamentos completos.

```python
from sklearn.model_selection import LeaveOneOut

loo = LeaveOneOut()
scores = cross_val_score(clf, X, y, cv=loo)
```

### 1.5 `cross_validate`: múltiplas métricas de uma vez

```python
from sklearn.model_selection import cross_validate

results = cross_validate(
    clf, X, y, cv=5,
    scoring=['accuracy', 'precision_macro', 'recall_macro', 'f1_macro'],
    return_train_score=True,
)
```

| Parâmetro            | Papel                                                                                  |
|----------------------|----------------------------------------------------------------------------------------|
| `cv`                 | número de folds (int) ou objeto *splitter* (`KFold`, `StratifiedKFold`, ...)           |
| `scoring`            | métrica única (str) ou lista de métricas                                               |
| `return_train_score` | também reporta o score no próprio conjunto de treino, útil para detectar *overfitting* |

---

## 2. Matriz de Confusão

Cruza a classe predita com a classe real. Para um problema binário:

$$
\begin{array}{c|cc}
& \text{Predita: Positivo} & \text{Predita: Negativo} \\
\hline
\text{Real: Positivo} & TP & FN \\
\text{Real: Negativo} & FP & TN \\
\end{array}
$$

```python
from sklearn.metrics import confusion_matrix, ConfusionMatrixDisplay

cm = confusion_matrix(y_test, y_pred, labels=clf.classes_)
disp = ConfusionMatrixDisplay(confusion_matrix=cm, display_labels=clf.classes_)
disp.plot(cmap='Blues')
```

- `labels` fixa a ordem das classes na matriz (importante para reprodutibilidade e para
  comparar matrizes entre execuções);
- `normalize='true' | 'pred' | 'all'` converte as contagens absolutas em proporções, útil
  para comparar datasets de tamanhos diferentes.

---

## 3. Avaliação de Classificadores Categóricos

| Medida               | Fórmula                                    | Função scikit-learn |
|----------------------|--------------------------------------------|---------------------|
| Acurácia             | $(TP+TN)/(P+N)$                            | `accuracy_score`    |
| Precisão             | $TP/(TP+FP)$                               | `precision_score`   |
| Revocação (*recall*) | $TP/(TP+FN)$                               | `recall_score`      |
| F1-score             | $2PR/(P+R)$                                | `f1_score`          |
| Fβ-score             | pondera *recall* β vezes mais que precisão | `fbeta_score`       |

```python
from sklearn.metrics import (
    accuracy_score, precision_score, recall_score, f1_score, classification_report,
)

print(f'Acurácia: {accuracy_score(y_test, y_pred):.3f}')
print(f'Precisão (macro): {precision_score(y_test, y_pred, average="macro"):.3f}')
print(f'Recall (macro): {recall_score(y_test, y_pred, average="macro"):.3f}')
print(classification_report(y_test, y_pred))
```

- `average='binary'` (padrão) só faz sentido em problemas de 2 classes;
- `average='macro' | 'micro' | 'weighted'` são necessários em multiclasse (ver Estudo
  Dirigido 6, Seção 1, para a definição formal de cada uma).

---

## 4. Avaliação de Classificadores Numéricos

Quando a saída é um valor contínuo (regressão), a avaliação passa a medir a magnitude do erro
entre o valor predito $p$ e o valor real $a$, em vez de um acerto/erro binário.

| Medida | Fórmula                                               | Função scikit-learn       |
|--------|-------------------------------------------------------|---------------------------|
| MAE    | $\frac{1}{n}\sum_i \lvert p_i-a_i\rvert$              | `mean_absolute_error`     |
| MSE    | $\frac{1}{n}\sum_i (p_i-a_i)^2$                       | `mean_squared_error`      |
| RMSE   | $\sqrt{MSE}$                                          | `root_mean_squared_error` |
| $R^2$  | $1 - \dfrac{\sum_i(p_i-a_i)^2}{\sum_i(a_i-\bar a)^2}$ | `r2_score`                |

```python
from sklearn.metrics import (
    mean_absolute_error, mean_squared_error, root_mean_squared_error, r2_score,
)

mae = mean_absolute_error(y_test, y_pred)
mse = mean_squared_error(y_test, y_pred)
rmse = root_mean_squared_error(y_test, y_pred)
r2 = r2_score(y_test, y_pred)
```

- $MSE$/$RMSE$ elevam a diferença ao quadrado, penalizando *outliers* mais que $MAE$;
- $R^2$ compara o modelo contra um preditor trivial que sempre prevê a média; equivale ao
  complemento do erro quadrático relativo ($R^2 = 1 - RSE$).

---

## 5. Otimização de Parâmetros (Grid Search)

Busca exaustiva por combinações de hiperparâmetros, avaliando cada combinação por validação
cruzada.

```python
from sklearn.model_selection import GridSearchCV
from sklearn.ensemble import RandomForestClassifier

param_grid = {
    'n_estimators': [100, 200, 400],
    'max_depth': [None, 10, 20],
    'min_samples_split': [2, 5, 10],
}

grid = GridSearchCV(
    RandomForestClassifier(random_state=42),
    param_grid=param_grid,
    cv=5,
    scoring='f1_macro',
    n_jobs=-1,
)
grid.fit(X_train, y_train)

print(grid.best_params_)
print(grid.best_score_)
best_model = grid.best_estimator_
```

- O custo cresce com o produto do tamanho de cada dimensão do grid × `cv`; em espaços de
  busca grandes, `RandomizedSearchCV` amostra um subconjunto aleatório de combinações;
- `refit=True` (padrão) já treina `best_estimator_` no conjunto de treino inteiro, usando os
  melhores parâmetros encontrados.

```python
from sklearn.model_selection import RandomizedSearchCV
from scipy.stats import randint

random_search = RandomizedSearchCV(
    RandomForestClassifier(random_state=42),
    param_distributions={'n_estimators': randint(50, 500), 'max_depth': randint(3, 30)},
    n_iter=20,
    cv=5,
    random_state=42,
)
```

---

## 6. Extra: Curvas de Validação

### 6.1 Curva de Validação (`validation_curve`)

Varre um único hiperparâmetro e mostra o score de treino vs. teste em cada valor, o que diagnostica
*underfitting* (ambos baixos) e *overfitting* (treino alto, teste baixo).

```python
from sklearn.model_selection import validation_curve
import numpy as np

param_range = [1, 2, 5, 10, 20, 50, None]
train_scores, test_scores = validation_curve(
    RandomForestClassifier(random_state=42), X, y,
    param_name='max_depth', param_range=param_range, cv=5,
)
```

### 6.2 Curva de Aprendizado (`learning_curve`)

Varre o tamanho do conjunto de treino, mostrando se coletar mais dados ajudaria o modelo.
Uma lacuna persistente entre treino e teste, mesmo com dados crescentes, indica alta variância
(o modelo se beneficiaria mais de regularização do que de mais dados).

```python
from sklearn.model_selection import learning_curve
import numpy as np

train_sizes, train_scores, test_scores = learning_curve(
    clf, X, y, cv=5, train_sizes=np.linspace(0.1, 1.0, 10),
)
```
