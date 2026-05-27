# Estudo Dirigido 3 - Respostas

## 1. Qual o comando principal para iniciar o treinamento de um modelo?

O método `fit(X_train, y_train)`. É ele que ajusta os parâmetros internos do modelo aos dados de treino.

---

## 2. Qual comando é utilizado para classificar novas amostras?

O método `predict(X_test)`, que retorna a classe prevista para cada amostra do conjunto passado.

---

## 3. Para que servem os pipelines?

Pipelines encadeiam etapas de pré-processamento e modelagem em um único objeto. Isso garante que as transformações sejam aplicadas de forma consistente em treino e teste, evitando vazamento de dados (*data leakage*) e simplificando o código.

---

## 4. Como podemos usar uma árvore de decisão para realizar uma predição numérica?

Usando `DecisionTreeRegressor` em vez de `DecisionTreeClassifier`. O regressor prevê um valor contínuo (a média dos valores das amostras no nó folha atingido) em vez de uma categoria.

---

## 5. O que são as fronteiras de decisão?

São as regiões do espaço de *features* onde o classificador muda a predição de uma classe para outra. Visualmente, são as linhas (ou superfícies, em dimensões maiores) que separam as regiões atribuídas a cada classe.

---

## 6. Qual comando é utilizado para particionar dados entre treino e teste? Quais são seus principais argumentos?

`train_test_split(X, y, ...)`. Principais argumentos:

- `test_size`: proporção ou número absoluto de amostras destinadas ao teste;
- `random_state`: semente aleatória para garantir reprodutibilidade;
- `stratify`: mantém a proporção de classes nos dois conjuntos.

---

## 7. Considerando um classificador KNN, como especificar quantos vizinhos devem ser considerados?

Pelo parâmetro `n_neighbors` na instanciação:

```python
KNeighborsClassifier(n_neighbors=5)
```

---

## 8. Qual o impacto de usar ponderação uniforme ou baseada em distância no KNN?

- Uniforme (`weights='uniform'`): todos os *k* vizinhos têm o mesmo peso na decisão, independentemente de quão longe estejam.
- Distância (`weights='distance'`): vizinhos mais próximos têm maior influência. Tende a ser mais preciso em regiões de fronteira, mas pode ser mais sensível a outliers próximos.

---

## 9. No Naive Bayes, como especificar as probabilidades a priori das classes diretamente?

Pelo parâmetro `priors` do `GaussianNB`:

```python
GaussianNB(priors=[0.3, 0.7])
```

Os valores devem somar 1 e seguir a mesma ordem das classes.

---

## 10. Nos datasets "moons", "circles" e "linearly separable", qual classificador tem melhor e pior eficácia?

| Dataset                | Melhor desempenho                              | Pior desempenho                 |
|------------------------|------------------------------------------------|---------------------------------|
| Moons (não-linear)     | RBF SVM, Random Forest                         | Naive Bayes, SVM linear         |
| Circles (circular)     | RBF SVM, Random Forest                         | SVM linear, Naive Bayes         |
| Linearly Separable     | Qualquer classificador linear (SVM, Log. Reg.) | Nenhum se destaca negativamente |

Classificadores lineares falham nos dois primeiros porque as fronteiras de decisão são curvas. O Naive Bayes assume independência entre *features* e distribuição gaussiana, o que não se encaixa bem nas formas geométricas de *moons* e *circles*.

---

## 11. O que é chamado de "caminho de decisão" em árvores de decisão?

É a sequência de nós percorrida desde a raiz até um nó folha para classificar uma amostra específica. Cada nó aplica uma condição sobre uma *feature*, e o caminho completo explica quais regras foram usadas para chegar à predição, tornando a árvore um modelo interpretável.
