# Introdução à classificação de dados

> Introdução ao problema de classificação em aprendizado de máquina: o que é
> classificar, o esquema geral de treinamento e predição, as características
> gerais dos modelos de representação de classes e o dilema viés-variância
> (subadaptação vs. superadaptação).

## O que é classificação de dados

**Classificação** é a tarefa de extrair modelos que descrevem classes de dados:
a partir de exemplos já rotulados, aprende-se uma descrição de cada classe que
permite atribuir rótulos a novas amostras. Duas distinções fundamentais situam
a tarefa dentro do aprendizado de máquina:

- Classificação categórica vs. predição numérica: na classificação a saída
  é um rótulo discreto (categórico, sem ordem implícita), como
  `safe`/`risky`; na predição numérica (regressão) a saída é um valor contínuo,
  como um preço ou uma temperatura. Ambas são tarefas preditivas, mas exigem
  modelos e métricas de avaliação diferentes.
- Aprendizado supervisionado vs. não supervisionado: a classificação é
  *supervisionada*, pois o treinamento usa amostras acompanhadas dos seus rótulos
  verdadeiros (a "supervisão"). No aprendizado não supervisionado (ex.:
  agrupamento/*clustering*) não há rótulos: o algoritmo precisa descobrir a
  estrutura das classes por conta própria.

Formalmente, a classificação pode ser vista como o aprendizado de uma função
de classificação:

$$y = f(X)$$

- $X$: amostra (vetor de atributos/*features* que descreve o objeto);
- $y$: classe (rótulo a ser predito);
- $f$: modelo (a função aprendida que mapeia amostras em classes).

O "modelo" $f$ pode assumir formas muito diferentes dependendo do algoritmo de
aprendizado. Os principais tipos de modelo são:

- regras de classificação e árvores de decisão: estruturas simbólicas e
  interpretáveis (ex.: `IF idade = jovem THEN risco = alto`);
- conjunto de pesos ou coordenadas, como os pesos de uma rede neural ou os
  coeficientes de um classificador linear;
- formulações matemáticas: funções, probabilidades etc. (ex.: as
  probabilidades condicionais de um Naïve Bayes);
- conjunto de amostras armazenadas: modelos baseados em instâncias
  (*lazy learning*), como o $k$-NN, em que "o modelo" é o próprio conjunto de
  treinamento e a generalização acontece só no momento da consulta.

---

## Esquema geral de classificação

O processo tem duas fases, ambas passando pela mesma etapa de extração de
características:

*Figura: pipeline em dois blocos. (a) Training: um `input` (documento,
imagem etc.) passa por um `feature extractor`, que produz o vetor de
`features`; o vetor, junto com o `label` verdadeiro, alimenta o
`machine learning algorithm`, que produz o modelo. (b) Prediction: um novo
`input` passa pelo mesmo `feature extractor`; o vetor de `features` resultante
é dado ao `classifier model` treinado, que devolve o `label` predito.*

Em forma de passos:

1. Treinamento: cada amostra rotulada é convertida em um vetor de
   *features*; o algoritmo de aprendizado consome pares (vetor, rótulo) e
   induz o modelo classificador.
2. Predição (uso): uma amostra nova, sem rótulo, é convertida em vetor
   pela mesma extração de características, e o modelo atribui a ela um rótulo.

Na prática, o extrator de características faz parte do sistema. Treino e
predição precisam usar a mesma representação, ou o modelo receberá vetores
incompatíveis com o que aprendeu.

### Ilustração de treinamento (exemplo: decisão de empréstimo)

*Figura: os dados de treinamento (`Training data`) alimentam um
`Classification algorithm`, que produz um conjunto de `Classification rules`.*

Dados de treinamento (atributos `age` e `income`; classe `loan_decision`):

| name         | age         | income | loan_decision |
|--------------|-------------|--------|---------------|
| Sandy Jones  | youth       | low    | risky         |
| Bill Lee     | youth       | low    | risky         |
| Caroline Fox | middle_aged | high   | safe          |
| Rick Field   | middle_aged | low    | risky         |
| Susan Lake   | senior      | low    | safe          |
| Claire Phips | senior      | medium | safe          |
| Joe Smith    | middle_aged | high   | safe          |
| ...          | ...         | ...    | ...           |

Regras de classificação aprendidas pelo algoritmo:

```text
IF age = youth THEN loan_decision = risky
IF income = high THEN loan_decision = safe
IF age = middle_aged AND income = low THEN loan_decision = risky
...
```

O atributo `name` é só um identificador e não é preditivo; as regras usam
apenas `age` e `income`. O modelo, aqui, é o próprio conjunto de regras: uma
representação simbólica e diretamente interpretável da função $f$.

### Ilustração de classificação (uso do modelo)

*Figura: as `Classification rules` são usadas de dois modos: sobre os
`Test data` (para medir a qualidade do modelo) e sobre `New data` (para
classificar amostras inéditas).*

Dados de teste (rotulados, mas não usados no treinamento; servem para estimar
a acurácia do modelo em dados que ele nunca viu):

| name         | age         | income | loan_decision |
|--------------|-------------|--------|---------------|
| Juan Bello   | senior      | low    | safe          |
| Sylvia Crest | middle_aged | low    | risky         |
| Anne Yee     | middle_aged | high   | safe          |
| ...          | ...         | ...    | ...           |

Dado novo, sem rótulo: `(John Henry, middle_aged, low)`. Qual a decisão de
empréstimo? Aplicando a terceira regra (`age = middle_aged AND income = low`),
o modelo responde `risky`.

A separação treino/teste é o que permite avaliar se o modelo de fato
*generaliza*: medir o erro nos próprios dados de treinamento superestima a
qualidade, pois o modelo pode simplesmente tê-los memorizado.

---

## Modelos de representação de classes

Os mesmos conceitos (classes) podem ser descritos com diferentes:

- modelos (regras, árvores, pesos, probabilidades, instâncias...);
- níveis de generalização (descrições mais genéricas ou mais específicas
  dos mesmos conceitos);
- eficácia preditiva (representações distintas erram em graus diferentes).

O aprendizado é uma busca de boas soluções, mas sem garantias de encontrar a
solução ótima: o espaço de hipóteses é gigantesco e os algoritmos usam
heurísticas (busca gulosa em árvores de decisão, gradiente em redes neurais
etc.), podendo parar em soluções apenas localmente boas.

A cadeia de consequências é a seguinte:

```text
Algoritmos diferentes
  -> Formas de representação diferentes
    -> Modelos diferentes
      -> Qualidades diferentes: eficácia vs. eficiência
```

A escolha do algoritmo determina a forma de representação; formas
distintas induzem modelos distintos para o mesmo problema; e esses modelos se
diferenciam tanto em *eficácia* (quão bem acertam) quanto em *eficiência*
(custo computacional de treinar e de classificar). Não existe representação
universalmente melhor; a escolha envolve compromissos entre acurácia,
interpretabilidade, custo de treinamento e custo de predição.

---

## Dilema viés-variância

O erro de generalização de um classificador pode ser decomposto em componentes
com origens diferentes. Dois deles estão no centro do dilema: **viés** e
**variância**. Eles puxam em direções opostas conforme a complexidade do
modelo, o que pode ser ilustrado com o contraste entre um ajuste *Simple* (reta
que passa longe de vários pontos) e um ajuste *Complex* (curva sinuosa que
passa por todos os pontos do treinamento).

### Viés

- Componente de erro proveniente das limitações do modelo de aprendizado:
  a família de hipóteses escolhida é restritiva demais para o problema.
- Relações importantes entre features e conceitos não são capturadas; é a
  **subadaptação** (*underfitting*).
- Baixa sensibilidade do modelo aos dados: trocar os dados de treinamento
  quase não muda o modelo aprendido.
- Consequência observável: erro geral similar de classificação usando modelos
  construídos com diferentes conjuntos de treinamento. O erro é
  sistemático e não depende da amostra sorteada.

Alto viés significa que:

- o modelo mantém o mesmo nível de adequação para diferentes conjuntos de
  dados;
- não importa quais dados sejam usados, o modelo resultante é sempre muito
  parecido (e igualmente limitado).

Exemplo típico: ajustar uma reta a dados cuja relação verdadeira é quadrática.
Qualquer subconjunto do treinamento produz praticamente a mesma reta, e ela
sempre erra de forma parecida, pois a limitação está na forma do modelo e não
nos dados.

### Variância

- Componente de erro proveniente do efeito dos dados de treinamento: o
  modelo é sensível demais à amostra específica usada para treiná-lo.
- Modelos capturam características indesejadas (ruídos) ou especificidades
  dos dados; é a **superadaptação** (*overfitting*).
- Alta sensibilidade da predição em relação aos dados de construção do
  modelo.
- Consequência observável: variação do erro de classificação de uma amostra
  utilizando modelos construídos com conjuntos de treinamento diferentes.
  A mesma amostra recebe predições instáveis dependendo do sorteio dos dados.

Alta variância significa que:

- a predição varia de acordo com os dados usados para criar o modelo;
- diferentes modelos (treinados com amostras diferentes do mesmo problema)
  geram diferentes predições para a mesma amostra.

Exemplo típico: um polinômio de grau muito alto que passa por todos os pontos
do treinamento, incluindo os ruidosos. Retirar ou adicionar poucos
pontos muda drasticamente a curva e, portanto, as predições.

### Problemas de alto viés e de alta variância

*Figura: dois gráficos de dispersão com os mesmos pontos. À esquerda
("Simple"), uma reta atravessa a nuvem de pontos sem acompanhá-los de perto
(modelo rígido). À direita ("Complex"), uma curva sinuosa passa por cima de cada
ponto (modelo que memorizou o treinamento).*

- Modelo muito simples (alto viés): usar mais ou menos pontos não traz
  muito impacto à função aprendida; o modelo é estável, mas
  sistematicamente incapaz de representar o conceito.
- Modelo muito complexo (alta variância): usar mais ou menos dados pode
  mudar completamente a predição; o modelo representa até demais, inclusive
  o ruído.

| Aspecto                      | Alto viés (modelo simples)                    | Alta variância (modelo complexo)        |
|------------------------------|-----------------------------------------------|-----------------------------------------|
| Origem do erro               | Limitação da família de modelos               | Sensibilidade aos dados de treinamento  |
| Fenômeno                     | Subadaptação (*underfitting*)                 | Superadaptação (*overfitting*)          |
| Sensibilidade aos dados      | Baixa: modelos parecidos com qualquer treino  | Alta: modelos mudam muito com o treino  |
| Erro entre treinos distintos | Similar (erro sistemático)                    | Variável (predições instáveis)          |
| Efeito de mais/menos pontos  | Pouco impacto na função                       | Pode mudar completamente a predição     |

### Resumindo: representação vs. generalização

- Modelo muito simples leva a alto viés.
- Modelo muito complexo leva a alta variância.
- O objetivo é o balanço da capacidade de representação vs. generalização.
  O modelo deve:
    - capturar adequadamente os conceitos dos dados de treinamento (ter
      capacidade de representação suficiente para não subadaptar);
    - ser geral o suficiente para identificar corretamente esses conceitos em
      amostras novas (não superadaptar ao treino).

Esse é o *dilema*: reduzir viés normalmente exige aumentar a complexidade do
modelo, o que tende a aumentar a variância, e vice-versa. Na prática, o ponto
de equilíbrio é buscado com escolha adequada da complexidade do modelo,
validação em dados separados do treinamento e técnicas de controle de
complexidade (regularização, poda de árvores, parada antecipada etc.).
