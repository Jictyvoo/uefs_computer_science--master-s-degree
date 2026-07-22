# Dividir e Conquistar

> A estratégia *divide and conquer*: decompor o problema em subproblemas menores,
> resolvê-los recursivamente e combinar as soluções. Análise via Teorema Mestre e
> estudo detalhado de dois algoritmos clássicos de ordenação: MergeSort e QuickSort.

## A estratégia de dividir e conquistar

Algoritmos de divisão e conquista consistem em quebrar o problema original em
problemas menores **recursivamente**. Se a instância do problema é pequena o
suficiente, ela é resolvida diretamente (caso base). Caso contrário, o problema
é resolvido em três etapas:

1. **Divisão**: subdividir o problema em instâncias menores do mesmo problema;
2. **Conquista**: cada subproblema é subdividido recursivamente até chegar em
   instâncias suficientemente pequenas, que podem ser resolvidas diretamente;
3. **Combinação**: as soluções dos subproblemas são combinadas para se obter uma
   solução para a instância original do problema.

Algoritmos baseados em divisão e conquista são, em geral, recursivos, e a
maioria divide o problema em subproblemas **da mesma natureza** de tamanho $n/b$.

**Vantagens:**

- Requerem um número menor de acessos à memória;
- São altamente paralelizáveis: se existem vários processadores disponíveis, a
  estratégia propicia eficiência.

**Três condições** indicam que a estratégia de divisão e conquista pode ser
utilizada com sucesso:

1. Deve ser possível decompor uma instância em sub-instâncias;
2. A combinação dos resultados deve ser eficiente (trivial, se possível);
3. As sub-instâncias devem ser mais ou menos do mesmo tamanho.

*Figura (Levitin): esquema geral da técnica - um problema de tamanho
$n$ é dividido em dois subproblemas de tamanho $n/2$; cada um gera sua solução
parcial; as duas soluções são combinadas na solução do problema original.*

### Exemplo introdutório: soma de uma lista de inteiros

Para somar uma lista de $n$ inteiros com dividir e conquistar:

- Divide-se a lista no meio e aplica-se o algoritmo recursivamente nas duas
  partes, até que a lista tenha apenas 1 elemento;
- A soma de uma lista com um único elemento é ele próprio (caso base);
- Adicionam-se os valores retornados recursivamente até obter o somatório total.

**Pontos para discussão:**

- Vale a pena utilizar o método dividir e conquistar para realizar a soma?
- Qual a complexidade da soma utilizando este método?
- O método é ideal para computação **paralela**, mas também pode ser aplicado
  para algoritmos sequenciais.

(As respostas são desenvolvidas na análise de complexidade a seguir e na seção
de exercícios.)

---

## Análise da complexidade

Tipicamente, pega-se uma instância de tamanho $n$, divide-se ela em $b$
instâncias de tamanho $n/b$, resolvem-se $a$ instâncias de tamanho $n/b$, e
utiliza-se um método de complexidade $f(n)$ para dividir as instâncias e
combinar os resultados. Isso gera a recorrência geral:

$$T(n) = a\,T\!\left(\frac{n}{b}\right) + f(n)$$

**Qual a relação de recorrência para o problema da soma?** A lista é dividida em
duas metades, cada metade é somada recursivamente e a combinação é uma única
adição (custo constante):

$$T(n) = T\!\left(\frac{n}{2}\right) + T\!\left(\frac{n}{2}\right) + f(n) = 2\,T\!\left(\frac{n}{2}\right) + 1$$

### Aplicando o Teorema Mestre à soma

Da recorrência $T(n) = 2T(n/2) + 1$ temos $a = 2$, $b = 2$ e $f(n) = 1$.
Testamos o **1º caso** do teorema: $f(n) \in O(n^{\log_b a - \varepsilon})$?

$$
\begin{aligned}
1 &\in O(n^{\log_2 2 - \varepsilon}) \\
1 &\in O(n^{1 - \varepsilon}) \\
1 &\le c \cdot n^{1-\varepsilon}, \quad \text{com } \varepsilon = 0{,}1 \\
1 &\le c \cdot n^{0{,}9}
\end{aligned}
$$

**Verdade!** Para qualquer constante positiva $c$, $1 \le c\,n^{0{,}9}$ será
verdade. Aplicando o teorema (1º caso):

$$T(n) \in \Theta(n^{\log_b a}) = \Theta(n^{\log_2 2}) = \Theta(n)$$

Ou seja, a soma por dividir e conquistar é $\Theta(n)$ - a mesma ordem da soma
sequencial com um laço simples.

---

## MergeSort

O MergeSort ordena um vetor seguindo exatamente o esquema de dividir e
conquistar:

- Se o vetor tem tamanho 1, então já está ordenado (caso base);
- Senão:
  - **Divisão**: divida o vetor de $n$ elementos em dois sub-vetores de tamanho $n/2$;
  - **Conquista**: ordene os dois vetores recursivamente usando o MergeSort;
  - **Combinação**: intercale (*merge*) os dois vetores para obter um vetor ordenado.

### Exemplo de execução

Traço da execução para o vetor `8 3 2 9 7 1 5 4` - primeiro a divisão até
sub-vetores unitários, depois as intercalações sucessivas:

```text
                      8 3 2 9 7 1 5 4
             8 3 2 9                 7 1 5 4          (divisão)
          8 3     2 9             7 1     5 4
         8   3   2   9           7   1   5   4
          3 8     2 9             1 7     4 5         (merge)
             2 3 8 9                 1 4 5 7
                      1 2 3 4 5 7 8 9
```

### Algoritmo Merge

O algoritmo Merge **só funciona para duas listas ordenadas**! Ele percorre as
duas listas em paralelo, sempre copiando o menor elemento corrente para a saída.

Exemplo com os dados `30 24 7 12 14 4 20 21 33 38 10 55`:

```text
30 24  7 12 14  4 20 21 33 38 10 55
          | divide os dados
30 24  7 12 14  4   |   20 21 33 38 10 55
          | ordena os dados (recursão)
 4  7 12 14 24 30   |   10 20 21 33 38 55
          | merge
 4  7 10 12 14 20 21 24 30 33 38 55
```

Pseudocódigo do Merge (Levitin):

```text
ALGORITHM Merge(B[0..p-1], C[0..q-1], A[0..p+q-1])
// Merges two sorted arrays into one sorted array
// Input: Arrays B[0..p-1] and C[0..q-1] both sorted
// Output: Sorted array A[0..p+q-1] of the elements of B and C
i ← 0;  j ← 0;  k ← 0
while i < p and j < q do
    if B[i] ≤ C[j]
        A[k] ← B[i];  i ← i + 1
    else
        A[k] ← C[j];  j ← j + 1
    k ← k + 1
if i = p
    copy C[j..q-1] to A[k..p+q-1]
else
    copy B[i..p-1] to A[k..p+q-1]
```

### Pseudocódigo do MergeSort

```text
ALGORITHM Mergesort(A[0..n-1])
// Sorts array A[0..n-1] by recursive mergesort
// Input: An array A[0..n-1] of orderable elements
// Output: Array A[0..n-1] sorted in nondecreasing order
if n > 1
    copy A[0..⌊n/2⌋-1] to B[0..⌊n/2⌋-1]
    copy A[⌊n/2⌋..n-1] to C[0..⌈n/2⌉-1]
    Mergesort(B[0..⌊n/2⌋-1])
    Mergesort(C[0..⌈n/2⌉-1])
    Merge(B, C, A)
```

**In place ou not in place?** ***Not in place!*** O algoritmo copia as metades
para vetores auxiliares $B$ e $C$, usando memória extra proporcional a $n$.

### Complexidade do MergeSort

*Figura (Levitin): a árvore de recursão do MergeSort - a metade
superior (divisões sucessivas) tem altura $\log n$; a metade inferior
(intercalações) realiza trabalho total $n \log n$.*

Analisando por fases:

- **Primeira fase - dividir** $\to \Theta(\log n)$: divide todas as listas pela
  metade até que a lista tenha tamanho 1;
- **Segunda fase - ordenar e fazer merge** $\to \Theta(n \log n)$:
  - agrupa as listas ordenadas;
  - junta pares de listas, dobrando o tamanho da lista a cada iteração $\to \Theta(\log n)$ iterações;
  - faz o merge; cada item é acessado 1 vez $\to \Theta(n)$ por iteração;
- **Complexidade total**: $\Theta(\log n + n \log n) = \Theta(n \log n)$.

### Complexidade via Teorema Mestre

A recorrência do MergeSort é $T(n) = 2T(n/2) + n$, com $a = 2$, $b = 2$ e
$f(n) = n$ (o merge é linear).

**Tentando o 1º caso** - $f(n) \in O(n^{\log_b a - \varepsilon})$:

$$
\begin{aligned}
n &\in O(n^{\log_2 2 - \varepsilon}) \\
n &\in O(n^{1-\varepsilon}) \\
n &\le c \cdot n^{1-\varepsilon}, \quad \text{com } \varepsilon = 0{,}1 \\
n &\le c \cdot n^{0{,}9} \\
\frac{n}{n^{0{,}9}} &\le c \\
n^{0{,}1} &\le c
\end{aligned}
$$

**Falso!** Não existe uma constante positiva $c > 0$ que torne
$n^{0{,}1} \le c$ verdadeira, pois $n$ tende ao infinito.

**Tentando o 2º caso** - $f(n) \in \Theta(n^{\log_b a})$:

$$
\begin{aligned}
n &\in \Theta(n^{\log_2 2}) \\
n &\in \Theta(n^1) \\
c_1 n^1 &\le n \le c_2 n^1, \quad \text{com } c_1 = c_2 = 1 \\
n^1 &\le n \le n^1
\end{aligned}
$$

**Verdade!** Aplicando o teorema (2º caso):

$$T(n) \in \Theta(n^{\log_b a} \log n) = \Theta(n^{\log_2 2} \log n) = \Theta(n \log n)$$

---

## QuickSort

O QuickSort seleciona um **pivô** e separa o conjunto de dados em três
subconjuntos:

1. Subconjunto de valores **menores** que o pivô;
2. Subconjunto de valores **iguais** ao pivô;
3. Subconjunto de valores **maiores** que o pivô.

Em seguida, repete o mesmo procedimento nos demais subconjuntos - exceto no
subconjunto de valores iguais ao pivô, que já está na posição final.

### Exemplo de execução

Vetor `85 24 63 45 17 31 96 50`, tomando o último elemento como pivô em cada
nível (o pivô de cada partição está destacado a seguir).

**Fase de divisão:**

```text
85 24 63 45 17 31 96 50          (pivô = 50)
[24 45 17 31]   [50]   [85 63 96]

24 45 17 31  (pivô = 31)  →  [24 17] [31] [45]
85 63 96     (pivô = 96)  →  [85 63] [96] [ ]

24 17  (pivô = 17)  →  [ ] [17] [24]
85 63  (pivô = 63)  →  [ ] [63] [85]
```

**Fase de conquista** (combinação: menores + pivô + maiores, de baixo para cima):

```text
[17] + [24]            →  17 24
[63] + [85]            →  63 85
[17 24] + [31] + [45]  →  17 24 31 45
[63 85] + [96]         →  63 85 96
[17 24 31 45] + [50] + [63 85 96]  →  17 24 31 45 50 63 85 96
```

### Pseudocódigo (versão com listas auxiliares)

```text
Algorithm 1: quickSort(A)
if |A| > 1 then
    p ← A[0]
    L ← ∅
    E ← {p}
    R ← ∅
    for i ← 1; i < |A|; i++ do
        if A[i] < p then
            L ← L + A[i]
        else if A[i] > p then
            R ← R + A[i]
        else
            E ← E + A[i]
    end
    L ← quickSort(L)
    R ← quickSort(R)
    return L + E + R
end
```

**Esse algoritmo é in place ou not in place?** ***Not in place!*** Ele constrói
as listas auxiliares $L$ (menores), $E$ (iguais) e $R$ (maiores) a cada chamada.

### QuickSort in place (partição de Hoare)

A versão *in-place* particiona o próprio vetor usando dois índices que avançam
um em direção ao outro, trocando elementos fora de lugar:

```text
Algorithm 2: quickSort(A, i, j)
if i < j then
    l ← i
    p ← j            // pivô: último elemento do trecho
    r ← j - 1
    while l ≤ r do
        while l ≤ r and A[l] < A[p] do
            l ← l + 1
        end
        while l ≤ r and A[r] > A[p] do
            r ← r - 1
        end
        if l ≤ r then
            swap(A, l, r)
            l ← l + 1
            r ← r - 1
        end
    end
    swap(A, l, p)     // coloca o pivô na posição final
    quickSort(A, i, l - 1)
    quickSort(A, l + 1, j)
end
```

**Esse particionamento já apareceu antes?** Sim - a *Lomuto partition*,
detalhada em [`08_diminuir_conquistar.md`](08_diminuir_conquistar.md). Essa
forma de particionar mostrada acima (***Hoare's partition***) é
**mais eficiente** que a Lomuto partition, porque faz **menos swaps**!

### Curiosidade histórica

C.A.R. Hoare, aos 26 anos, inventou o algoritmo em 1960 enquanto trabalhava em
um projeto de tradução automática de russo para inglês. Segundo o próprio
Hoare, sua primeira ideia de como ordenar as palavras foi o bubblesort e, "por
um incrível golpe de sorte", a segunda foi o Quicksort. Vinte anos depois,
recebeu o Turing Award por "contribuições fundamentais à definição e ao projeto
de linguagens de programação"; em 1980, também foi condecorado cavaleiro
(*knighted*) por serviços à educação e à ciência da computação. [1]

### Complexidade do QuickSort

**Caso esperado.** *Figura: árvore de recursão balanceada - a altura
esperada é $O(\log n)$ e o trabalho de particionamento em cada nível é $O(n)$.*
Com $O(\log n)$ níveis custando $O(n)$ cada:

$$T(n) \in O(n \log n)$$

**Pior caso.** Ocorre, por exemplo, quando a lista **já está ordenada** e o
pivô é o último elemento: a partição fica totalmente desbalanceada, removendo
apenas o pivô a cada nível.

```text
17 24 31 45 50 63 85 96        (pivô = 96)
[17 24 31 45 50 63 85]  [96]
[17 24 31 45 50 63]  [85]      (pivô = 85)
[17 24 31 45 50]  [63]         (pivô = 63)
[17 24 31 45]  [50]            (pivô = 50)
...
```

*Figura: árvore de recursão degenerada - altura $O(n)$, com custo
$O(n)$ por nível.* A complexidade resultante é:

$$T(n) \in O(n^2)$$

### Amenizando o pior caso

Há várias formas de **amenizar** o pior caso:

- Selecionar um número aleatório para ser o pivô;
- Pegar uma média entre o menor e o maior valor.

Porém, **não tem como evitar** o pior caso - uma saída prática é verificar se o
QuickSort está demorando demais e trocar por outro algoritmo (é a ideia por
trás de algoritmos híbridos como o *introsort*, que muda para heapsort quando a
recursão fica profunda demais).

---

## Resumo comparativo

| Algoritmo | Melhor caso | Caso médio | Pior caso | *In place*? | Observações |
|---|---|---|---|---|---|
| MergeSort | $\Theta(n \log n)$ | $\Theta(n \log n)$ | $\Theta(n \log n)$ | Não | Custo garantido; usa $O(n)$ de memória extra |
| QuickSort | $O(n \log n)$ | $O(n \log n)$ | $O(n^2)$ | Sim (partição de Hoare/Lomuto) | Pior caso em entrada ordenada com pivô ruim; mitigável com pivô aleatório |

---

## Exercícios

### Questão 1

Qual a relação de recorrência para o problema da soma de uma lista de $n$
inteiros por dividir e conquistar, e qual a sua complexidade?

**Resolução:** A lista é dividida em duas metades somadas recursivamente, e a
combinação (uma adição) tem custo constante:

$$T(n) = T\!\left(\frac{n}{2}\right) + T\!\left(\frac{n}{2}\right) + f(n) = 2\,T\!\left(\frac{n}{2}\right) + 1$$

Aplicando o Teorema Mestre com $a = 2$, $b = 2$, $f(n) = 1$, testa-se o 1º
caso, $f(n) \in O(n^{\log_b a - \varepsilon})$:

$$
\begin{aligned}
1 &\in O(n^{\log_2 2 - \varepsilon}) = O(n^{1-\varepsilon}) \\
1 &\le c \cdot n^{0{,}9} \quad (\varepsilon = 0{,}1)
\end{aligned}
$$

A desigualdade vale para qualquer constante positiva $c$ - verdade! Logo, pelo
1º caso, $T(n) \in \Theta(n^{\log_2 2}) = \Theta(n)$.

### Questão 2

Vale a pena utilizar o método dividir e conquistar para realizar a soma?

**Resolução:** Em um algoritmo **sequencial**, não: a complexidade obtida é
$\Theta(n)$, exatamente a mesma de um laço simples que acumula a soma, mas com
o custo adicional das chamadas recursivas (pilha de recursão). A vantagem real
aparece na **computação paralela**: como as duas metades são independentes,
podem ser somadas simultaneamente por processadores distintos, reduzindo o
tempo de resposta - que é justamente o cenário em que este método é ideal.

### Questão 3

O MergeSort é *in place* ou *not in place*?

**Resolução:** ***Not in place!*** Como mostra o pseudocódigo, cada chamada
copia as duas metades do vetor para vetores auxiliares $B$ e $C$ antes de
ordená-las e intercalá-las, exigindo memória extra proporcional a $n$.

### Questão 4

A versão do QuickSort com listas auxiliares (Algorithm 1) é *in place* ou
*not in place*? E como a versão *in place* se relaciona com o que já foi
estudado?

**Resolução:** ***Not in place!*** - o Algorithm 1 cria as listas auxiliares
$L$, $E$ e $R$ a cada chamada. A versão *in place* (Algorithm 2) particiona o
próprio vetor; o particionamento já estudado antes é a **Lomuto partition**, e
a forma usada no Algorithm 2 (**Hoare's partition**) é mais eficiente porque
faz menos *swaps*.

---

## Referências

- [1] LEVITIN, A. **Introduction to The Design and Analysis of Algorithms**. 3ª edição, Pearson, 2012.
