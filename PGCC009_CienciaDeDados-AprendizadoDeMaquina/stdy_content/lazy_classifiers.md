# Classificação: lazy classifiers (k-NN)

> Aprendizado baseado em instância/memória (*lazy learning*): o k-NN e seu
> princípio de funcionamento, o impacto da escolha de $k$ e do número de
> instâncias, aspectos práticos (normalização, empates, dados ausentes),
> estruturas para busca eficiente (kD-tree, LSH), predição numérica e
> abordagens análogas (raio de cobertura e votação ponderada).

## Aprendizado baseado em instância/memória

A maioria dos métodos de classificação vistos até aqui é *eager* (ansiosa):
usa as instâncias de treinamento para criar um modelo que as generaliza
(árvore de decisão, rede neural, regras...). Nesses métodos:

- o custo de treinamento é alto (construir o modelo exige processamento);
- o custo de predição é baixo (basta consultar o modelo pronto).

No aprendizado baseado em instância/memória (*lazy learning*,
*instance-based learning*, *memory-based learning*) a lógica se inverte: o
conhecimento é representado pelas próprias instâncias que foram
memorizadas, sem fase de indução de modelo. Consequências diretas:

- custo baixo de treinamento (treinar = armazenar os exemplos);
- custo alto de predição (cada classificação exige comparar o novo objeto
  com as instâncias armazenadas).

Por adiar todo o trabalho para o momento da consulta, esses métodos são
chamados de *lazy* (preguiçosos), em oposição aos *eager*.

| Característica                | Métodos *eager* (modelo) | Métodos *lazy* (instância) |
|-------------------------------|--------------------------|----------------------------|
| Representação do conhecimento | Modelo induzido          | As próprias instâncias     |
| Custo de treinamento          | Alto                     | Baixo                      |
| Custo de predição             | Baixo                    | Alto                       |

---

## k-NN (k-Nearest Neighbors)

O k-NN é o representante clássico do aprendizado baseado em instância. Para
classificar um objeto desconhecido, encontram-se os $k$ exemplos de
treinamento mais próximos dele (segundo uma medida de distância, tipicamente
a euclidiana) e atribui-se a classe majoritária entre esses vizinhos.

*Figura: espaço bidimensional com instâncias da Classe 1 (quadrados)
e da Classe 2 (círculos), e um objeto desconhecido `?` (estrela) entre as duas
regiões. Círculos concêntricos em torno de `?` delimitam os vizinhos
considerados: com $k = 3$, os 3 vizinhos mais próximos da estrela são
majoritariamente da Classe 2 e o objeto é classificado como Classe 2; ampliando
para $k = 5$, entram mais vizinhos da Classe 1 no raio e a decisão muda, o
que mostra que o resultado depende diretamente de $k$.*

Para dois objetos $x = (x_1, \dots, x_d)$ e $y = (y_1, \dots, y_d)$, a
distância euclidiana usual é

$$d(x, y) = \sqrt{\sum_{i=1}^{d} (x_i - y_i)^2}$$

O algoritmo, em alto nível:

```text
kNN(x, D, k):
    para cada instância (xi, ci) em D:
        calcule d(x, xi)
    selecione as k instâncias com menor distância
    retorne a classe majoritária entre os k vizinhos
```

### O impacto do número de vizinhos (k)

A escolha de $k$ controla o compromisso entre viés e variância do classificador:

- Se $k$ é muito grande: todas as amostras tendem a ser classificadas como
  da classe mais frequente do conjunto de treinamento. No extremo
  $k = n$, o k-NN vira um classificador majoritário que ignora a posição do
  objeto no espaço (viés alto, decisão excessivamente suavizada).
- Se $k$ é muito pequeno: grande sensibilidade em relação aos dados de
  treinamento; pequenas variações no treinamento (um ruído, um *outlier*)
  podem gerar grandes impactos de classificação. No extremo $k = 1$, a fronteira
  de decisão fica extremamente irregular (variância alta, tendência a
  *overfitting*).

Escolhendo o $k$:

- *Cross-validation* (validação cruzada);
- utilizar um conjunto de validação para escolher o valor de $k$ que
  maximiza a eficácia (testa-se uma faixa de valores e mantém-se o melhor).

### O impacto do uso de muitas instâncias

- O custo computacional está diretamente relacionado ao número de instâncias
  memorizadas: a cada predição calculam-se distâncias para (potencialmente)
  todas elas, com custo $O(n \cdot d)$ por consulta na busca exaustiva.
- Nem todas as instâncias são úteis ou necessárias: exemplos redundantes ou
  ruidosos podem ser descartados sem perda de eficácia.
- Regiões homogêneas do espaço podem ser representadas com uma menor densidade
  de amostras: onde só existe uma classe, poucos protótipos bastam para
  preservar a fronteira de decisão.

*Figura: sequência (A)-(D) mostrando um conjunto de pontos sendo
progressivamente condensado, do conjunto completo (A) até uma versão reduzida
(D) em que regiões internas homogêneas são representadas por poucos
protótipos, mantendo apenas a densidade necessária perto das fronteiras entre
classes.*

---

## Aspectos práticos

### Escala e tipos de atributos

- Medidas de distância tradicionais assumem que todos os atributos são
  igualmente importantes. Na prática isso raramente é verdade: atributos com
  escalas maiores dominam a soma de quadrados da distância euclidiana.
- Atributos precisam ser normalizados para evitar dominação:
    - **Min-Max**: reescala cada atributo para um intervalo fixo (tipicamente
      $[0, 1]$): $x' = \dfrac{x - x_{\min}}{x_{\max} - x_{\min}}$;
    - ***z-score***: centraliza e reescala pela dispersão:
      $x' = \dfrac{x - \mu}{\sigma}$, onde $\mu$ é a média e $\sigma$ o
      desvio-padrão do atributo.
- Estratégias específicas devem ser utilizadas para computar distâncias
  considerando diferentes tipos de atributo: atributos nominais, ordinais,
  binários e numéricos exigem tratamentos distintos (e.g., distância 0/1 para
  nominais, chamada *overlap*, e combinação ponderada de contribuições
  heterogêneas como na medida de Gower).

### Empates na votação

Pode haver empate no número de vizinhos para diferentes classes. Estratégias:

- classificação binária: usar $k$ ímpar, pois com duas classes um número
  ímpar de votantes nunca empata;
- classificação multiclasse (o $k$ ímpar não elimina empates):
    - sorteio entre as classes empatadas;
    - escolher a classe mais frequente (a priori) entre as empatadas;
    - usar outro valor para $k$, e.g., decidir o empate com 1-NN (a classe do
      vizinho mais próximo).

---

## Pontos fortes

- Poucas suposições: assume apenas que objetos mais próximos são mais
  parecidos (hipótese de suavidade local) e não impõe forma paramétrica à
  fronteira de decisão.
- Parametrização simples: apenas $k$ e a medida de distância.
- Modelo atualizado de modo simples pela adição de novos objetos: aprender
  com um exemplo novo é apenas memorizá-lo, sem retreinamento.
- Abordagem naturalmente multiclasse: a votação funciona para qualquer
  número de classes, sem decomposições um-contra-todos.

## Pontos fracos

- Não tolerante a dados ausentes: sem o valor de um atributo não há como
  computar a distância naquela dimensão (é preciso imputar ou adaptar a medida).
- Sensível a atributos irrelevantes ou muito dependentes: atributos que nada
  dizem sobre a classe (ou redundantes entre si) distorcem a distância e
  degradam a vizinhança; a chamada maldição da dimensionalidade agrava isso.
- Sensível a *outliers*: exemplos ruidosos memorizados participam da votação
  e podem contaminar vizinhanças, especialmente com $k$ pequeno.
- Custo alto de armazenamento/memorização: todo o conjunto de treinamento
  precisa ficar disponível na predição.
- Custo alto de cômputo de distâncias a cada consulta. Técnicas de
  aproximação/aceleração:
    - kD-tree: indicada para poucos atributos e dados contínuos;
    - redução de dimensionalidade antes da busca;
    - para dados esparsos com alta dimensionalidade (e.g., texto):
      índice invertido.

---

## k-NN eficiente

### kD-tree

Árvore binária que particiona recursivamente o espaço de atributos para evitar
a comparação exaustiva com todas as instâncias:

- Particionamento iterativo com base na mediana: em cada nó, escolhe-se uma
  dimensão e divide-se o conjunto pela mediana dos valores naquela dimensão,
  gerando duas metades balanceadas;
- Seleção de dimensões aleatoriamente ou baseada em máxima variância (a
  dimensão que mais espalha os dados tende a produzir cortes mais informativos);
- Busca aproximada ou exata (*backtracking*): desce-se a árvore até a folha
  que contém a região da consulta (busca aproximada); para garantir exatidão,
  volta-se pelos nós visitados verificando se a hiperesfera de raio igual à
  melhor distância atual cruza o hiperplano de corte; se cruza, o outro ramo
  também precisa ser explorado.

*Figura: kD-tree construída sobre pontos 2D (e.g.
$(1{,}9), (2{,}3), (4{,}1), (3{,}7), (5{,}4), (6{,}8), (7{,}2), (8{,}8), (7{,}9), (9{,}6)$),
com os cortes pela mediana desenhados como retas verticais/horizontais no
plano; a consulta cai em uma célula (região sombreada) e o círculo tracejado da
melhor distância atual indica quais células vizinhas o backtracking ainda
precisa visitar.*

### Locality-Sensitive Hashing (LSH)

- Particionamento iterativo com hiperplanos aleatórios: cada hiperplano
  divide o espaço em dois; a combinação de vários hiperplanos define "baldes"
  (regiões), e objetos próximos tendem a cair no mesmo balde e a busca é feita
  só dentro do balde da consulta.
- O processo é repetido múltiplas vezes (várias tabelas hash com hiperplanos
  independentes) para reduzir a chance de vizinhos verdadeiros serem separados
  por um corte infeliz. A busca resultante é aproximada, mas muito mais rápida
  em alta dimensão.

*Figura: o mesmo conjunto de pontos 2D particionado por retas
aleatórias (hiperplanos) em cores distintas; a região da consulta fica
delimitada pela interseção dos cortes, e repetições com novos hiperplanos geram
partições alternativas.*

---

## k-NN para predição numérica

O k-NN também resolve regressão: em vez de votar em uma classe, a predição para
um objeto $x$ é a média dos valores-alvo dos $k$ vizinhos mais próximos:

$$\hat{y}(x) = \frac{1}{k} \sum_{x_i \in N_k(x)} y_i$$

*Figura: pontos de treinamento $(x, y)$ sobre uma curva suave e as
predições para $X = 4$ com diferentes $k$: 1-NN retorna o valor do vizinho
mais próximo; 2-NN e 3-NN retornam médias progressivamente mais suavizadas
(valores decrescentes no gráfico à medida que $k$ cresce, pois entram vizinhos
mais distantes). A figura também contrasta interpolação
(prever em $X = 4$, dentro da faixa coberta pelos dados) e extrapolação
(prever em $X = 0$, fora da faixa, região onde o k-NN é pouco confiável).*

O efeito de $k$ é análogo ao caso de classificação: $k$ pequeno segue o ruído
dos dados; $k$ grande suaviza demais e aproxima a predição da média global.

---

## Abordagens análogas

Duas variações do princípio de vizinhança:

- **Raio de cobertura** (janela de Parzen / *Parzen window*): em vez de fixar o
  número de vizinhos, fixa-se um diâmetro (raio) para a seleção dos
  vizinhos votantes: votam todos os exemplos dentro da região de raio fixo
  em torno do objeto. O número de votantes passa a variar com a densidade
  local: regiões densas têm muitos votantes, regiões esparsas têm poucos (ou
  nenhum).

  *Figura: comparação entre 3-NN (círculo que cresce até englobar
  exatamente 3 vizinhos) e a Parzen window (círculo de raio fixo $R$, dentro do
  qual votam quantos exemplos houver).*

- **Votação ponderada**: a importância do voto de cada vizinho depende da sua
  proximidade em relação ao objeto sendo classificado, e vizinhos mais
  próximos pesam mais. Um esquema comum usa o inverso da distância (ou do seu
  quadrado) como peso, $w_i = 1/d(x, x_i)^2$, somando-se os pesos por classe em
  vez de contar votos. Isso atenua o efeito de vizinhos distantes e reduz
  empates.

  *Figura: função de peso decrescente com a distância ao objeto de
  consulta: o peso do voto cai suavemente à medida que o vizinho fica mais
  longe.*

---

## Bibliografia

- Jiawei Han, Micheline Kamber & Jian Pei. *Data Mining - Concepts and
  Techniques*. Morgan Kaufmann, 2012.
- Ian Witten & Eibe Frank. *Data Mining - Practical Machine Learning Tools and
  Techniques*. Elsevier, 2005.
