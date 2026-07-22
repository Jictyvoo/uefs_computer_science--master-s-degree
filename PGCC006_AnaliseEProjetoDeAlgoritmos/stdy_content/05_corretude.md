# Corretude de Algoritmos

> Como provar formalmente que um algoritmo está correto: revisão de indução
> matemática (base, hipótese e passo), o conceito de invariante de laço e duas
> provas completas de corretude - busca sequencial e busca binária.

## Indução matemática

Indução matemática é uma técnica de prova usada para demonstrar a verdade de
um número infinito de proposições. Em vez de verificar cada caso um a um (o
que seria impossível), prova-se um caso inicial e uma regra de propagação que
"empurra" a validade para todos os demais casos.

É usada para provar resultados sobre uma grande variedade de objetos
discretos, entre eles:

- fórmulas fechadas para sequências (somatórios, produtos);
- complexidade de algoritmos (soluções de recorrências, por exemplo);
- corretude de alguns tipos de programas de computador;
- teoremas sobre grafos e árvores;
- uma grande quantidade de equações e inequações.

### A ilustração da escada

Imagine que você deseja subir em uma escada sem fim. Como saber se você será
capaz de alcançar um degrau arbitrariamente alto? Suponha que sejam
verdadeiras as seguintes afirmações sobre as suas habilidades de subir
escadas:

1. Você pode alcançar o primeiro degrau.
2. Ao chegar a um degrau qualquer, você sempre pode passar ao degrau seguinte
   (uma implicação).

Pela sentença 1, garantimos que é possível alcançar o degrau 1. Pela
sentença 2, garantimos que é possível alcançar o degrau 2; aplicando a
sentença 2 de novo, alcançamos o degrau 3, e assim por diante. Como provar
(garantir) que podemos alcançar um degrau $n$ qualquer? É exatamente isso que
a indução formaliza.

### As três etapas da indução

Supondo que a afirmação que desejamos provar é feita sobre os números
naturais, a indução matemática é composta das seguintes três etapas:

1. **Base da indução**: provar que a afirmação é válida para os casos
   triviais - o menor valor possível para o qual queremos provar a afirmação
   (em geral, provar que vale para $0$ ou $1$).
2. **Hipótese de indução**: assumir a validade da afirmação para um certo
   valor $k$.
3. **Passo da indução**: provar que a hipótese é válida para valores maiores
   que $k$ (nesse caso, $k + 1$) utilizando manipulações algébricas.

### Por que a indução funciona?

Observe que não definimos exatamente quem é $k$: a hipótese vale para um
valor *arbitrário*. Isso significa que, ao provar o passo, provamos que:

- se a afirmação vale para 1, vale para 2;
- se vale para 2, vale para 3;
- se vale para 3, vale para 4, e assim por diante;
- ou seja, vale para qualquer valor.

A base ancora a cadeia de implicações no primeiro caso concreto, e o passo
propaga a validade indefinidamente - exatamente como na escada.

### Exemplo 1 - soma dos n primeiros naturais

Suponha que se deseja provar que:

$$1 + 2 + 3 + \dots + n = \frac{n(n+1)}{2}$$

**Base da indução**: para $n = 1$, a soma é igual a 1, e a fórmula confere:

$$\frac{n(n+1)}{2} = \frac{1(1+1)}{2} = 1$$

**Hipótese de indução**: assumimos que, para um valor $k$ qualquer, temos:

$$1 + 2 + 3 + \dots + k = \frac{k(k+1)}{2}$$

**Passo da indução**: queremos provar que a fórmula vale para $k + 1$, isto
é, que $1 + 2 + \dots + k + (k+1) = \frac{(k+1)\big((k+1)+1\big)}{2} =
\frac{(k+1)(k+2)}{2}$. Pela hipótese de indução, a fórmula é válida para a
soma $1 + 2 + \dots + k$, então:

$$
\begin{aligned}
1 + 2 + 3 + \dots + k + (k+1) &= \frac{k(k+1)}{2} + (k+1) \\
&= \frac{k(k+1) + 2(k+1)}{2} \\
&= \frac{(k+1)(k+2)}{2}
\end{aligned}
$$

Logo, a afirmação é válida para qualquer valor $k$, como queríamos
demonstrar. $\blacksquare$

### Exemplo 2 - soma dos n primeiros ímpares

Prove que a soma dos $n$ primeiros inteiros positivos ímpares é $n^2$:

$$1 + 3 + 5 + \dots + (2n - 1) = n^2$$

**Base da indução**: para $n = 1$, a soma é 1 e $n^2 = 1^2 = 1$. Confere.

**Hipótese de indução**: assumimos que a afirmação é válida para um valor $k$
qualquer, ou seja:

$$1 + 3 + 5 + \dots + (2k - 1) = k^2$$

**Passo da indução**: queremos provar que
$1 + 3 + 5 + \dots + (2k-1) + \big(2(k+1) - 1\big) = (k+1)^2$. Pela hipótese
de indução, a soma dos termos até $2k - 1$ vale $k^2$, então:

$$
\begin{aligned}
1 + 3 + \dots + (2k-1) + \big(2(k+1) - 1\big) &= k^2 + 2(k+1) - 1 \\
&= k^2 + 2k + 2 - 1 \\
&= k^2 + 2k + 1 \\
&= (k+1)^2
\end{aligned}
$$

Logo, a afirmação é válida para qualquer valor $k$, como queríamos
demonstrar. $\blacksquare$

---

## Invariante de laço

**Definição**: um *invariante de um laço* é uma propriedade que relaciona as
variáveis do algoritmo a cada execução completa do laço. Ele deve ser
escolhido de modo que, ao término do laço, tenha-se uma propriedade útil para
mostrar a corretude do algoritmo.

A estratégia "típica" para mostrar a corretude de um algoritmo iterativo
através de invariantes segue os seguintes passos (note o paralelo direto com
as três etapas da indução):

1. **Inicialização**: mostre que o invariante vale no início da primeira
   iteração (trivial, em geral).
2. **Manutenção**: suponha que o invariante vale no início de uma iteração
   qualquer e prove que ele vale no início da próxima iteração.
3. **Término**: conclua que, se o algoritmo para e o invariante vale no
   início da última iteração, então o algoritmo é correto.

Na notação usada a seguir, $P(i)$ denota a propriedade (o invariante) válida
no início da $i$-ésima iteração do laço.

---

## Corretude da busca sequencial

O primeiro algoritmo analisado é a busca sequencial (*sequential search*):

```text
Algorithm 1: SequentialSearch(V[0..n-1], x)
  input : um vetor V de n elementos e uma chave de busca x
  output: o índice do primeiro elemento de V cujo valor é igual a x,
          ou -1 se tal elemento não existe
1  i <- 0
2  while i < n and V[i] != x do
3      i++
4  end
5  if i < n then
6      return i
7  else
8      return -1
9  end
```

**Qual é o invariante principal?** No início da $i$-ésima iteração, a chave
ainda não foi encontrada em nenhuma posição já examinada:

$$P(i) = x \notin V[0..i-1]$$

### Prova por indução sobre o invariante

**Caso base**: para $i = 0$, o invariante afirma
$x \notin V[0..i-1] \Rightarrow x \notin V[0..0-1] \Rightarrow x \notin V[0..-1]$.
Como $V[0..-1]$ é um intervalo vazio, a afirmação é verdadeira *por
vacuidade*. Logo, $P(0)$ é verdade.

**Hipótese de indução**:

$$P(i) = x \notin V[0..i-1] \text{ é verdade.}$$

**Passo da indução**: seja $i'$ o valor de $i$ no início da $i'$-ésima
iteração. Queremos provar que $P(i') = x \notin V[0..i'-1]$ é verdade.

- Pela hipótese de indução temos $x \notin V[0..i-1]$ - (1).
- Como o algoritmo não saiu do laço, a condição da linha 2 era verdadeira, ou
  seja, $V[i] \ne x$ - (2).
- A partir de (1) e (2) temos $x \notin V[0..i]$.
- Como $i'$ é o valor de $i$ na próxima iteração, temos
  $i' = i + 1 \Rightarrow i' - 1 = i$, e portanto
  $x \notin V[0..i] \Rightarrow x \notin V[0..i'-1]$, como queríamos
  demonstrar. $\blacksquare$

**Após o laço** (término):

- Se $i < n$ e $x \notin V[0..i-1]$, então $x$ está na posição $i$ de $V$,
  pois a busca é sequencial (o laço só parou antes do fim porque
  $V[i] = x$) - e o algoritmo retorna $i$ corretamente.
- Se $i = n$, significa que todo o vetor foi percorrido, $x \notin V[0..i-1]$
  (isto é, $x \notin V[0..n-1]$), e é retornado $-1$, que representa a
  ausência de $x$ no vetor.
- Portanto, o invariante é válido ao término e o algoritmo é correto.

---

## Corretude da busca binária

O segundo algoritmo é a busca binária (*binary search*) sobre um vetor
ordenado:

```text
Algorithm 2: BinarySearch(V[0..n-1], x)
  input : um vetor V[0..n-1] ordenado em ordem crescente e uma
          chave de busca x
  output: um índice de elemento do vetor igual a x, ou -1 se tal
          elemento não existe
 1  e <- -1
 2  d <- n
 3  while e < d - 1 do
 4      m <- floor((e + d) / 2)
 5      if V[m] < x then
 6          e <- m
 7      else
 8          d <- m
 9      end
10  end
11  if V[d] == x then
12      return d
13  else
14      return -1
15  end
```

Aqui $e$ (esquerda) e $d$ (direita) delimitam a região ainda não descartada:
tudo à esquerda (inclusive $e$) é menor que $x$ e tudo à direita (inclusive
$d$) é maior ou igual a $x$.

**Qual é o invariante principal?**

$$P(i) = V[0..e] < x \le V[d..n-1]$$

ou seja, no início da $i$-ésima iteração todos os elementos de $V[0..e]$ são
menores que $x$ e todos os elementos de $V[d..n-1]$ são maiores ou iguais a
$x$.

### Prova por indução sobre o invariante

**Caso base**: no início, $e = -1$ e $d = n$. Então:

- $V[0..e] < x \Rightarrow V[0..-1] < x$ - verdade por vacuidade (intervalo
  vazio);
- $V[d..n-1] \ge x \Rightarrow V[n..n-1] \ge x$ - verdade por vacuidade
  (intervalo vazio).

Logo, $P(0)$ é verdade.

**Hipótese de indução**:

$$P(i) = V[0..e] < x \le V[d..n-1] \text{ é verdade.}$$

**Passo da indução**: sejam $e'$ e $d'$ os valores de $e$ e $d$ no início da
$i'$-ésima iteração. Queremos provar que
$P(i') = V[0..e'] < x \le V[d'..n-1]$ é verdade. Temos 2 casos, conforme a
comparação da linha 5:

1. $V[m] < x$: neste caso, o algoritmo faz $e' = m$ e $d' = d$.
2. $V[m] \ge x$: neste caso, o algoritmo faz $e' = e$ e $d' = m$.

**No 1º caso**, $V[m] < x$ e $V$ está ordenado, logo todos os elementos até a
posição $m$ também são menores que $x$:
$V[0..m] < x \Rightarrow V[0..e'] < x$. Pela hipótese de indução,
$V[d..n-1] \ge x \Rightarrow V[d'..n-1] \ge x$ (pois $d' = d$). Logo, $P(i')$
é verdade no 1º caso.

**No 2º caso**, $V[m] \ge x$ e $V$ está ordenado, logo todos os elementos da
posição $m$ em diante são maiores ou iguais a $x$:
$V[m..n-1] \ge x \Rightarrow V[d'..n-1] \ge x$. Pela hipótese de indução,
$V[0..e] < x \Rightarrow V[0..e'] < x$ (pois $e' = e$). Logo, $P(i')$ é
verdade no 2º caso. $\blacksquare$

**Após o laço** (término):

- O invariante $V[0..e] < x \le V[d..n-1]$ também é válido após o laço; como
  o laço termina quando $e \ge d - 1$ (a região central foi esgotada), se $x$
  estiver no vetor ele somente pode estar na posição $d$ - e isso ocorre se
  $V[d] = x$, caso em que o algoritmo retorna $d$.
- Se $x$ não estiver no vetor, $-1$ é retornado.
- Portanto, o algoritmo é correto.

---

## Síntese

| Conceito | Papel na prova de corretude |
|---|---|
| Base da indução / inicialização | O invariante vale antes da 1ª iteração (em geral, por vacuidade) |
| Hipótese + passo / manutenção | Se o invariante vale no início de uma iteração, vale no início da próxima |
| Término | Invariante ao fim do laço + condição de parada implicam a saída correta |

A prova de corretude de um algoritmo iterativo é, essencialmente, uma prova
por indução no número de iterações, em que o invariante de laço faz o papel
da proposição $P(i)$.

## Referências

- CORMEN, T. H.; LEISERSON, C. E.; RIVEST, R. L.; STEIN, C. **Algoritmos**. 3ª edição, Elsevier, 2012.
