# Classificação: árvores de decisão

> Modelo de classificação baseado em *dividir e conquistar*: como árvores de
> decisão são construídas por particionamento recursivo dos dados, como o
> atributo de particionamento é escolhido (Entropia/Ganho no ID3, Taxa de
> Ganho no C4.5, índice de Gini no CART) e como a poda (pré e pós) melhora a
> generalização do modelo.

## O que são árvores de decisão?

Uma árvore de decisão é um modelo de classificação em forma de árvore em que:

- cada **nó interno** representa um teste sobre um atributo (ex.:
  `Outlook = ?`);
- cada **ramo** representa um resultado possível do teste (ex.: `Sunny`,
  `Overcast`, `Rainy`);
- cada **folha** representa uma classe (o rótulo atribuído às amostras que
  chegam até ela).

### Características gerais

- Não exigem conhecimento do domínio: a estrutura é induzida diretamente
  dos dados, sem necessidade de especialista para definir regras.
- Algoritmos não paramétricos: nenhuma suposição sobre a distribuição dos
  dados (diferente, por exemplo, de Naive Bayes gaussiano).
- Dados multidimensionais: lidam naturalmente com muitos atributos,
  discretos e contínuos.
- Multiclasse: suportam problemas com mais de duas classes sem adaptação.
- Modelo compreensível por humanos: a árvore pode ser lida como um
  conjunto de regras `se-então`, o que facilita interpretação e auditoria.
- Indução e classificação com baixo custo: treinar é relativamente
  barato e classificar uma amostra é apenas percorrer um caminho da raiz até
  uma folha.
- Bons resultados para múltiplas aplicações práticas.

### Exemplo: a base *weather* (jogar ou não?)

A base clássica usada aqui trata de decidir se um jogo acontece (`Play`) a
partir das condições do tempo. São 14 tuplas, 4 atributos preditores e a
classe `Play` (9 `Yes`, 5 `No`):

| Outlook  | Temperature | Humidity | Windy | Play |
|----------|-------------|----------|-------|------|
| Sunny    | Hot         | High     | False | No   |
| Sunny    | Hot         | High     | True  | No   |
| Overcast | Hot         | High     | False | Yes  |
| Rainy    | Mild        | High     | False | Yes  |
| Rainy    | Cool        | Normal   | False | Yes  |
| Rainy    | Cool        | Normal   | True  | No   |
| Overcast | Cool        | Normal   | True  | Yes  |
| Sunny    | Mild        | High     | False | No   |
| Sunny    | Cool        | Normal   | False | Yes  |
| Rainy    | Mild        | Normal   | False | Yes  |
| Sunny    | Mild        | Normal   | True  | Yes  |
| Overcast | Mild        | High     | True  | Yes  |
| Overcast | Hot         | Normal   | False | Yes  |
| Rainy    | Mild        | High     | True  | No   |

A árvore de decisão induzida a partir dessa base é:

```text
Outlook?
├── Sunny    → Humidity?
│              ├── High   → No
│              └── Normal → Yes
├── Overcast → Yes
└── Rainy    → Windy?
               ├── False → Yes
               └── True  → No
```

### Como classificar uma amostra?

Para classificar uma nova amostra, percorre-se a árvore da raiz até uma
folha, seguindo em cada nó o ramo correspondente ao valor do atributo na
amostra. Por exemplo, a amostra `(Outlook=Rainy, Temperature=Mild,
Humidity=Normal, Windy=False)` segue o caminho `Outlook = Rainy` →
`Windy = False` → folha `Yes`. Nem todos os atributos são necessariamente
testados: `Temperature` e `Humidity` são ignorados nesse caminho.

---

## Modelo geral de construção: dividir e conquistar

A construção segue a estratégia *divide and conquer* (dividir para
conquistar), de forma recursiva e gulosa (*greedy*, top-down):

1. Começa-se com todas as tuplas de treino em um único nó (a raiz,
   representada por "???" enquanto o atributo ainda não foi escolhido).
2. Escolhe-se o "melhor" atributo de particionamento segundo algum
   critério de seleção (ver seção seguinte).
3. Particiona-se o conjunto de tuplas em subconjuntos, um por ramo/valor
   do atributo escolhido.
4. Repete-se recursivamente o processo em cada partição que ainda não é
   "pura", usando apenas as tuplas daquela partição (e sem reutilizar o
   atributo já gasto no caminho, no caso de atributos discretos).

### O processo passo a passo na base *weather*

Na base *weather*, a construção segue esta sequência:

- Candidatos para a raiz: quatro particionamentos possíveis, (A)
  `Outlook` (ramos Sunny/Overcast/Rainy), (B) `Temperature` (Hot/Mild/Cool),
  (C) `Humidity` (High/Normal), (D) `Windy` (False/True). Sob cada ramo
  listam-se as classes das tuplas que caem ali.
- `Outlook` é escolhido como raiz. A partição `Overcast` é pura (4 tuplas,
  todas `Yes`) e vira folha imediatamente. As partições
  `Sunny` (2 `Yes`, 3 `No`) e `Rainy` (3 `Yes`, 2 `No`) ainda são impuras e
  recebem novos nós "???".
- Recursão no ramo `Sunny`: os candidatos são (A) `Temperature`, (B)
  `Humidity`, (C) `Windy`. `Humidity` gera duas partições puras
  (`High` → 3 `No`; `Normal` → 2 `Yes`) e é escolhido.
- Recursão no ramo `Rainy`: analogamente, `Windy` separa perfeitamente
  (`False` → 3 `Yes`; `True` → 2 `No`).
- O processo termina quando todos os ramos terminam em folhas, produzindo a
  árvore final mostrada acima.

### Critérios de parada

A recursão em um nó para quando:

- todas as tuplas no nó pertencem à mesma classe: o nó vira folha com essa
  classe (partição pura);
- não existem outros atributos para particionamento: a classe da folha é
  definida por votação majoritária entre as amostras no nó;
- não existem amostras no ramo: cria-se uma folha com a classe mais
  frequente nos dados (do nó pai).

---

## Cenários de particionamento

A forma do particionamento depende do tipo do atributo e do tipo de árvore
desejada:

| Cenário                                | Teste no nó                       | Ramos                                                                   | Exemplo                                   |
|----------------------------------------|-----------------------------------|-------------------------------------------------------------------------|-------------------------------------------|
| Atributo discreto                      | $A?$                              | um ramo por valor conhecido $a_1, a_2, \ldots, a_v$                     | `color?` → red, green, blue, ...          |
| Atributo contínuo                      | $A?$ com ponto de corte           | dois ramos: $A \le \mathit{split\_point}$ e $A > \mathit{split\_point}$ | `income?` → $\le 42{.}000$ e $> 42{.}000$ |
| Atributo discreto + árvore binária     | teste de pertinência $A \in S_A?$ | dois ramos: `yes` / `no`                                                | `color ∈ {red, green}?`                   |

No caso contínuo, o ponto de corte (*split point*) é tipicamente escolhido
entre os pontos médios de valores adjacentes ordenados, avaliando qual corte
maximiza o critério de seleção. No caso binário sobre atributo discreto
(usado pelo CART), $S_A$ é um subconjunto dos valores de $A$.

---

## Critérios de seleção de atributos de particionamento

A escolha do atributo em cada nó é a decisão central do algoritmo. Aspectos
gerais associados à escolha:

- Número de partições: atributos com muitos valores geram árvores
  largas; particionamentos binários geram árvores mais profundas;
- Pureza: o quanto cada partição resultante se aproxima de conter tuplas
  de uma única classe;
- Profundidade: árvores mais rasas tendem a ser mais simples e
  generalizar melhor.

A medida de base usada é a Informação (Entropia). Os algoritmos clássicos são:

| Algoritmo | Critério de particionamento                       |
|-----------|---------------------------------------------------|
| ID3       | Ganho de informação (*Information Gain*)          |
| C4.5      | Taxa de Ganho (*Gain Ratio*)                      |
| CART      | Particionamento binário baseado no índice de Gini |

### Entropia e Ganho de Informação (ID3)

A entropia (informação esperada) de um conjunto $D$ com $m$ classes, em que
$p_i$ é a proporção de tuplas da classe $C_i$, é:

$$\mathrm{Info}(D) = -\sum_{i=1}^{m} p_i \log_2 p_i$$

Ela mede a impureza: vale $0$ quando o conjunto é puro e é máxima
($\log_2 m$; $1$ bit no caso binário) quando as classes estão equilibradas.
Após particionar $D$ pelo atributo $A$ em $v$ partições $D_1, \ldots, D_v$, a
informação ainda necessária é a média ponderada das entropias das partições:

$$\mathrm{Info}_A(D) = \sum_{j=1}^{v} \frac{|D_j|}{|D|} \cdot \mathrm{Info}(D_j)$$

O **ganho de informação** do atributo é a redução de entropia obtida:

$$\mathrm{Gain}(A) = \mathrm{Info}(D) - \mathrm{Info}_A(D)$$

O ID3 escolhe, em cada nó, o atributo de maior ganho.

Exemplo na base *weather*: $D$ tem 14 tuplas, com 9 `Yes` e 5 `No`:

$$
\begin{aligned}
\mathrm{Info}(D) &= -\tfrac{9}{14}\log_2\tfrac{9}{14} - \tfrac{5}{14}\log_2\tfrac{5}{14} \approx 0{,}940 \text{ bits} \\
\mathrm{Info}_{\mathrm{Outlook}}(D) &= \tfrac{5}{14}\,\mathrm{Info}(2,3) + \tfrac{4}{14}\,\mathrm{Info}(4,0) + \tfrac{5}{14}\,\mathrm{Info}(3,2) \\
&= \tfrac{5}{14}(0{,}971) + \tfrac{4}{14}(0) + \tfrac{5}{14}(0{,}971) \approx 0{,}694 \\
\mathrm{Gain}(\mathrm{Outlook}) &= 0{,}940 - 0{,}694 \approx 0{,}247
\end{aligned}
$$

Comparando com os demais atributos: $\mathrm{Gain}(\mathrm{Humidity}) \approx
0{,}151$, $\mathrm{Gain}(\mathrm{Windy}) \approx 0{,}048$ e
$\mathrm{Gain}(\mathrm{Temperature}) \approx 0{,}029$; por isso `Outlook` é
escolhido para a raiz. A partição `Overcast` tem entropia zero (pura) e é a
que vira folha de imediato.

### Taxa de Ganho (C4.5)

O ganho de informação é enviesado a favor de atributos com muitos
valores (um atributo identificador único produziria partições todas puras e
ganho máximo, mas inútil para generalização). O C4.5 corrige isso
normalizando o ganho pela informação do próprio particionamento
(*split information*):

$$\mathrm{SplitInfo}_A(D) = -\sum_{j=1}^{v} \frac{|D_j|}{|D|} \log_2 \frac{|D_j|}{|D|}, \qquad \mathrm{GainRatio}(A) = \frac{\mathrm{Gain}(A)}{\mathrm{SplitInfo}_A(D)}$$

Escolhe-se o atributo de maior taxa de ganho. Para `Outlook`:
$\mathrm{SplitInfo} = -\tfrac{5}{14}\log_2\tfrac{5}{14} -
\tfrac{4}{14}\log_2\tfrac{4}{14} - \tfrac{5}{14}\log_2\tfrac{5}{14} \approx
1{,}577$, logo $\mathrm{GainRatio}(\mathrm{Outlook}) \approx 0{,}247/1{,}577
\approx 0{,}156$.

### Índice de Gini (CART)

O CART usa a impureza de Gini e só faz particionamentos binários:

$$\mathrm{Gini}(D) = 1 - \sum_{i=1}^{m} p_i^2$$

Para um particionamento binário de $D$ em $D_1$ e $D_2$:

$$\mathrm{Gini}_A(D) = \frac{|D_1|}{|D|}\,\mathrm{Gini}(D_1) + \frac{|D_2|}{|D|}\,\mathrm{Gini}(D_2)$$

Escolhe-se o atributo (e o subconjunto/ponto de corte) que minimiza
$\mathrm{Gini}_A(D)$, o que equivale a maximizar a redução de impureza
$\Delta\mathrm{Gini}(A) = \mathrm{Gini}(D) - \mathrm{Gini}_A(D)$. Na base
*weather*, $\mathrm{Gini}(D) = 1 - (\tfrac{9}{14})^2 - (\tfrac{5}{14})^2
\approx 0{,}459$.

---

## Otimização baseada em poda

Árvores induzidas até a pureza total tendem a se ajustar demais ao treino.
Objetivos da poda (*pruning*):

- reduzir o efeito de *outliers*: ramos criados só para acomodar ruído
  ou exceções são removidos;
- evitar/reduzir *overfitting* (sobreajuste);
- aumentar a generalização, com melhor desempenho em dados não vistos;
- reduzir o tamanho, a complexidade e o custo da árvore, já que árvores
  menores são mais interpretáveis e mais baratas de usar.

### Abordagens

- **Pré-poda** (*pre-pruning*): interrompe a ramificação durante a
  construção, usando um critério de parada adicional (por exemplo, um
  limiar mínimo de informação, ganho, taxa de ganho etc.). Se o melhor
  particionamento não atinge o limiar, cria-se uma folha com a classe
  mais frequente do nó. Risco: parar cedo demais e perder particionamentos
  úteis mais profundos (horizonte limitado).
- **Pós-poda** (*post-pruning*): constrói-se a árvore completa e depois
  removem-se subárvores, substituindo cada uma por uma folha rotulada
  com a classe mais frequente da subárvore. Costuma dar resultados
  melhores que a pré-poda, ao custo de construir a árvore inteira primeiro.

*Figura: uma árvore com nós internos $A_1?, A_2?, \ldots, A_5?$ e
folhas `class A`/`class B`; a subárvore enraizada em $A_5?$ é destacada e, na
árvore podada, substituída por uma única folha `class B`, que é a classe mais
frequente entre as folhas daquela subárvore.*

---

## Resumindo

- O modelo geral de construção é baseado em divisão e conquista:
  particionamento recursivo e guloso do conjunto de treino.
- A seleção do atributo de particionamento é decisiva. Entropia/Ganho
  (ID3), Taxa de Ganho (C4.5) e índice de Gini (CART) são os critérios
  clássicos.
- A poda pode aprimorar as árvores: menos sobreajuste, mais
  generalização, menor custo e complexidade.

---

## Exercícios

### Questão 1

Usando a árvore induzida para a base *weather* (seção acima), classifique a
amostra `(Outlook=Rainy, Temperature=Cool, Humidity=Normal, Windy=True)`,
mostrando o caminho percorrido nó a nó.

Resolução:

Percorre-se a árvore testando apenas os atributos presentes nos nós do
caminho, ignorando os demais:

1. Raiz: `Outlook = Rainy`, então segue-se para o ramo `Rainy`;
2. Nó `Rainy`: testa `Windy`. Na amostra, `Windy = True`, então segue-se para
   a folha `True`;
3. Folha atingida: `No`.

`Temperature` e `Humidity` nunca são consultados nesse caminho; apenas
`Outlook` e `Windy` importam para essa amostra. Essa mesma combinação
de valores aparece na base de treino (linha `Rainy, Cool, Normal, True, No`),
e a árvore reproduz corretamente o rótulo observado.

### Questão 2

Calcule o ganho de informação $\mathrm{Gain}(\mathrm{Windy})$ para a raiz da
árvore (conjunto $D$ completo, 14 tuplas, 9 `Yes` e 5 `No`), sabendo que
`Windy = False` ocorre em 8 tuplas (6 `Yes`, 2 `No`) e `Windy = True` ocorre
em 6 tuplas (3 `Yes`, 3 `No`). Compare com $\mathrm{Gain}(\mathrm{Outlook})
\approx 0{,}247$ já calculado e diga se `Windy` seria uma escolha melhor para
a raiz.

Resolução:

Entropia de cada partição de `Windy`:

$$
\begin{aligned}
\mathrm{Info}(D_{\mathrm{False}}) &= -\tfrac{6}{8}\log_2\tfrac{6}{8} - \tfrac{2}{8}\log_2\tfrac{2}{8} \approx 0{,}811 \\
\mathrm{Info}(D_{\mathrm{True}}) &= -\tfrac{3}{6}\log_2\tfrac{3}{6} - \tfrac{3}{6}\log_2\tfrac{3}{6} = 1{,}000
\end{aligned}
$$

Entropia ponderada após o particionamento por `Windy`:

$$
\begin{aligned}
\mathrm{Info}_{\mathrm{Windy}}(D) &= \tfrac{8}{14}(0{,}811) + \tfrac{6}{14}(1{,}000) \\
&\approx 0{,}463 + 0{,}429 = 0{,}892
\end{aligned}
$$

Como $\mathrm{Info}(D) \approx 0{,}940$ (calculado anteriormente):

$$\mathrm{Gain}(\mathrm{Windy}) = 0{,}940 - 0{,}892 \approx 0{,}048$$

Como $0{,}048 \ll 0{,}247 = \mathrm{Gain}(\mathrm{Outlook})$, `Windy` seria uma
escolha muito pior que `Outlook` para a raiz: suas partições ficam
relativamente impuras (a partição `True` nem sequer reduz a incerteza, com
entropia máxima de $1$ bit), enquanto `Outlook` já isola uma partição pura
(`Overcast`). Isso confirma a ordem em que `Outlook` é escolhido para
particionar a raiz e `Windy` só é usado mais tarde, já dentro do ramo
`Rainy`, onde consegue separar perfeitamente as 5 tuplas restantes.

---

## Bibliografia

- Jiawei Han, Micheline Kamber & Jian Pei. *Data Mining - Concepts and
  Techniques*. Morgan Kaufmann, 2012.
- Ian Witten & Eibe Frank. *Data Mining - Practical Machine Learning Tools and
  Techniques*. Elsevier, 2005.
- Charu Aggarwal. *Data Mining - The Textbook*. Springer, 2015.
- Mohammed J. Zaki & Wagner Meira Jr. *Data Mining and Analysis - Fundamental
  Concepts and Algorithms*. Cambridge University Press, 2014.
- Max Bramer. *Principles of Data Mining*. Springer, 2016.
