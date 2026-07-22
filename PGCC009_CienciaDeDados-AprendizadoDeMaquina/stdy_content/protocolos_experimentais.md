# Protocolos experimentais

> Segunda parte de "Avaliação e Seleção de Classificadores": como estimar o
> poder de generalização de um classificador e evitar enviesamento na análise
> de eficácia: construção de datasets, particionamento treino/teste e os
> protocolos holdout, *cross-validation* (k-fold, leave-one-out, estratificada)
> e bootstrap.

## Contextualização

A avaliação experimental de classificadores tem três objetivos principais:

- Estimar a eficácia para predições futuras: quão bem o modelo vai se
  comportar sobre dados que ele nunca viu (poder de generalização);
- Comparar diferentes modelos de classificação sob as mesmas condições;
- Selecionar um modelo a ser usado para um determinado dataset.

As duas perguntas centrais que orientam este tema são: *como estimar o poder de
generalização de um classificador?* e *como evitar enviesamento na análise de
eficácia?*

Dependendo do protocolo escolhido, o grau da estimativa obtida pode ser:

- **Pessimista**: tende a subestimar a eficácia real (ex.: treinar com menos
  dados do que se teria na prática);
- **Otimista**: tende a superestimar (ex.: vazamento de informação do teste
  para o treino);
- **Ponderada**: combina componentes pessimistas e otimistas para compensar
  os vieses (ex.: bootstrap 0,632).

De modo geral, é preciso atender a diversas restrições experimentais para
garantir rigor científico e confiabilidade do estudo.

---

## Construção de datasets

Antes de avaliar qualquer modelo é preciso construir o conjunto de dados, e
isso envolve regras gerais:

- Como coletar os dados?
- O que se quer predizer? (define o rótulo/alvo)
- Quais as restrições dos dados? (conjunto de amostras independentes,
  amostras ranqueadas etc.)

Trabalhar com um dataset construído e fixado traz vantagens:

- Reprodutibilidade: outros pesquisadores podem repetir o experimento
  exatamente;
- Avaliação offline: não depende de usuários ou de um sistema em
  produção para medir eficácia.

E também dificuldades:

- Anotação: a construção do *ground-truth* (rótulos de referência) é
  custosa, geralmente manual, e pode introduzir ruído/discordância entre
  anotadores.

---

## Fluxo genérico de classificação supervisionada

*Figura: pipeline em duas fases (fonte: NLTK book, cap. 6).
(a) Treinamento: cada entrada (input) passa por um extrator de características
(feature extractor) que produz o vetor de features; o par (features, label)
alimenta o algoritmo de aprendizado de máquina, que produz o modelo.
(b) Predição: uma nova entrada passa pelo mesmo extrator de características e
o vetor de features é dado ao modelo classificador, que emite o label
previsto.*

Sobre esse fluxo:

- Treino e teste devem conter dados compatíveis (mesma distribuição, mesmo
  processo de extração de features) para garantir uma boa estimativa de
  eficácia.
- Por que não usar os dados de treino para testar? Porque o modelo já
  "viu" essas amostras: a acurácia medida sobre o treino é uma estimativa
  otimista e não mede generalização; um modelo que apenas memoriza o treino
  pareceria perfeito.
- Generalização vs. *overfitting*: o objetivo é um modelo que capture o
  padrão geral dos dados; um modelo sobreajustado tem eficácia alta no treino
  e baixa em dados novos. A avaliação em dados separados de teste é o que
  permite detectar isso.

Os protocolos experimentais cobertos são holdout, *cross-validation* (k-fold,
leave-one-out, k-fold estratificada) e bootstrap.

---

## Holdout

Parte dos dados é usada para treino e outra parte para teste, com separação
aleatória (proporções típicas: $2/3 + 1/3$, $90\% + 10\%$, etc.).
Em geral é útil para grandes bases de dados, em que mesmo a fração de
teste ainda é numerosa o suficiente para uma estimativa estável.

**Holdout repetido**: o holdout pode ser realizado $N$ vezes (com sorteios
diferentes da partição) e os resultados médios são utilizados, reduzindo a
variância da estimativa devida a uma partição particular.

Riscos do holdout:

- Particionamento inadequado dos dados;
- Treino e/ou teste não representativos: classes raras, por exemplo, podem
  ficar ausentes (ou super-representadas) em uma das partições.

Dilema fundamental do holdout:

- Mais dados no treino resultam em um classificador melhor;
- Mais dados no teste resultam em uma estimativa de eficácia mais precisa.

Como o dataset é finito, todo ponto dado ao teste é tirado do treino e
vice-versa. Os protocolos seguintes atacam esse dilema.

---

## K-fold cross-validation

Os dados são particionados em $k$ conjuntos (*folds*) de aproximadamente o
mesmo tamanho. Em cada iteração:

- Treino = $k - 1$ folds;
- Teste = 1 fold (diferente a cada iteração).

Ao final das $k$ iterações, cada fold foi usado como teste exatamente uma vez,
e a avaliação pode ser feita pela média dos resultados das iterações.

*Figura: tabela com 5 folds × 5 iterações; na iteração $i$, o fold
$i$ é TEST e os demais são TRAIN (legenda: "dataset partitioned into folds").*

```text
              FOLD 1   FOLD 2   FOLD 3   FOLD 4   FOLD 5
ITERATION 1   TRAIN    TRAIN    TRAIN    TRAIN    TEST
ITERATION 2   TRAIN    TRAIN    TRAIN    TEST     TRAIN
ITERATION 3   TRAIN    TRAIN    TEST     TRAIN    TRAIN
ITERATION 4   TRAIN    TEST     TRAIN    TRAIN    TRAIN
ITERATION 5   TEST     TRAIN    TRAIN    TRAIN    TRAIN
```

Vantagens:

- O conjunto de treino é ampliado com o aumento do número de folds (com
  $k$ folds, cada treino usa fração $(k-1)/k$ dos dados);
- O teste é realizado com todas as amostras do dataset (cada uma aparece
  em exatamente um fold de teste);
- É possível estimar a variância dos resultados entre os folds, o que dá
  uma noção da estabilidade do classificador.

## Leave-one-out cross-validation

Caso extremo do k-fold com $k = N$ (número de amostras):

- Treino = $N - 1$ amostras;
- Teste = 1 amostra por iteração, percorrendo todas as $N$ amostras.

*Figura: barra com N células representando o dataset; em cada linha,
uma célula diferente é marcada como "teste" (a primeira, depois a segunda, ...,
até a última), e todas as demais são treino.*

Características:

- Maior conjunto de treinamento possível: a estimativa quase não sofre o
  viés pessimista de treinar com menos dados;
- Maior custo computacional: são $N$ treinamentos completos;
- Possibilidade de desbalanceamento do número de amostras (de cada classe)
  entre treino e teste, já que o teste unitário não tem como refletir a distribuição
  de classes.

## K-fold cross-validation estratificada

Variante do k-fold em que a partição preserva a distribuição de classes:

- A distribuição das amostras em cada fold é similar à do conjunto de dados
  completo;
- O número de amostras de cada classe em um fold é proporcional ao número
  de amostras da classe no conjunto completo.

*Figura: esquema de 3 folds em que cada fold alterna o bloco de teste
mantendo blocos de treino ao redor.*

*Figura: gráfico de barras "Class Distributions" com duas classes
desbalanceadas (majoritária M e minoritária F) e, ao lado, os rounds 1-5 do
k-fold, cada um reproduzindo aproximadamente as mesmas proporções de classe
dentro de cada fold.*

A estratificação é especialmente importante com classes raras/desbalanceadas,
mitigando o risco (visto no holdout) de um fold ficar sem
exemplares de alguma classe.

---

## Bootstrap

Protocolo de **amostragem com reposição** para formar o conjunto de treino:

- As amostras selecionadas são mantidas no conjunto de candidatas (não são
  removidas após o sorteio);
- A mesma amostra pode ser selecionada mais de uma vez (duplicatas no
  treino);
- As amostras não selecionadas em nenhum sorteio são usadas como
  conjunto de teste (amostras *out-of-bag*).

### Bootstrap 0,632

- Dataset com $N$ amostras;
- A amostragem de treino sorteia $N$ amostras aleatórias com reposição
  (incluindo duplicatas);
- Para diversas (muitas) execuções, na média:
    - $63{,}2\%$ das amostras distintas compõem o treinamento;
    - $36{,}8\%$ restantes compõem o teste.

Esses números vêm da probabilidade de uma amostra específica nunca ser
sorteada em $N$ tentativas: $(1 - 1/N)^N \approx e^{-1} \approx 0{,}368$;
logo a chance de entrar no treino é $1 - e^{-1} \approx 0{,}632$.

Para $k$ execuções do bootstrap, a acurácia do modelo $M$ é estimada de forma
ponderada, combinando a acurácia de cada modelo $M_i$ sobre o conjunto de
teste (parcela pessimista) e sobre o dataset completo (parcela otimista):

$$Acc(M) = \frac{1}{k} \sum_{i=1}^{k} \left( 0{,}632 \times Acc(M_i)_{test\_set} + 0{,}368 \times Acc(M_i)_{data\_set} \right)$$

### Quando usar e vieses

- Em geral recomendado apenas com datasets pequenos (quando holdout ou
  k-fold deixariam treino/teste escassos demais);
- O termo $Acc(M_i)_{test\_set}$ é uma estimativa relativamente
  pessimista: apenas $63{,}2\%$ das amostras foram usadas no treinamento
  (com 10-fold cross-validation, $90\%$ das amostras seriam usadas);
- O termo $Acc(M_i)_{data\_set}$ é uma estimativa relativamente otimista:
  muitas amostras utilizadas para o treinamento também são utilizadas na etapa
  de teste (o dataset completo inclui o treino).

A ponderação $0{,}632/0{,}368$ compensa um viés com o outro, produzindo a
estimativa ponderada mencionada na contextualização.

---

## Evitando enviesamento

Dois pontos em que o vazamento de informação enviesa a avaliação:

- Na estimativa de predição futura: não testar com dados usados para
  treinamento;
- No ajuste de parâmetros/otimização: não utilizar resultados de avaliação
  com o *testset* para guiar a escolha de hiperparâmetros ou de modelo. Se o
  teste orienta o ajuste, ele deixa de ser uma amostra "nunca vista" e a
  estimativa final fica otimista.

A solução é particionar os dados em três conjuntos: treinamento, validação e
teste.

*Figura: barra dividida em 50% MODEL-BUILDING (construção do
classificador), 25% VALIDATION, para tuning e model selection (otimização ou
seleção de classificador) e 25% TESTING DATA (avaliação do classificador
otimizado); treino + validação juntos formam a parte "used for building tuned
model".*

- Treinamento: construção do classificador;
- Validação: otimização/ajuste de hiperparâmetros e seleção de modelo;
- Teste: avaliação final do classificador otimizado, usado uma única vez.

## Maximizando conjuntos de dados

Depois que os papéis dos três conjuntos foram cumpridos, os dados podem ser
reaproveitados para não desperdiçar amostras:

- Após a otimização, pode-se fundir treino e validação para a
  construção do classificador a ser avaliado (os hiperparâmetros já estão
  fixados; re-treina-se com mais dados e avalia-se no teste intocado);
- Na construção do classificador a ser implantado (produção), pode-se
  fundir treino, validação e teste: a estimativa de eficácia já foi
  obtida, então o modelo final entregue usa todos os dados disponíveis.

---

## Bibliografia

- Jiawei Han, Micheline Kamber & Jian Pei. *Data Mining - Concepts and
  Techniques*. Morgan Kaufman, 2012.
- Ian Witten & Eibe Frank. *Data Mining - Practical Machine Learning Tools and
  Techniques*. Elsevier, 2005.
- Charu Aggarwal. *Data Mining - The Textbook*. Springer, 2015.
- Mohammed J. Zaki & Wagner Meira Jr. *Data Mining and Analysis - Fundamental
  Concepts and Algorithms*. Cambridge University Press, 2014.
- Max Bramer. *Principles of Data Mining*. Springer, 2016.
