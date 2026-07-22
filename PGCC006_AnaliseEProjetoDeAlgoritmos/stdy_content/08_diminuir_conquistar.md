# Diminuir e Conquistar

> Técnica *decrease and conquer* e suas três variações (diminuir por constante, por fator constante e pelo tamanho de uma variável), com três estudos de caso: Insertion Sort ($\Theta(n^2)$ no pior caso), Busca Binária ($\Theta(\log n)$) e o problema da mediana/seleção resolvido pelo QuickSelect com partição de Lomuto.

## A técnica diminuir e conquistar

Diminuir e conquistar (*decrease and conquer*) é uma técnica de projeto de algoritmos que explora a relação entre a solução para uma instância do problema e a solução para uma instância **menor** do mesmo problema. Diferentemente de dividir e conquistar, que quebra o problema em vários subproblemas, aqui a cada passo trabalha-se com **uma única** instância reduzida.

Há três principais variações:

- **Diminuir por uma constante**;
- **Diminuir por um fator constante**;
- **Diminuir pelo tamanho de uma variável**.

### Diminuir por uma constante

O tamanho da instância é reduzido pela **mesma constante** em cada iteração do algoritmo - tipicamente, essa constante é igual a um.

*Diagrama (Levitin): um problema de tamanho $n$ gera um subproblema de tamanho $n-1$; a solução do subproblema é estendida para a solução do problema original.*

**Exemplo:** calcular $a^n$ usando $a^n = a^{n-1} \cdot a$:

$$f(n) = \begin{cases} f(n-1) \cdot a & n > 0 \\ 1 & n = 0 \end{cases}$$

Cada chamada reduz o expoente em exatamente 1, logo são feitas $n$ multiplicações - custo $\Theta(n)$.

### Diminuir por um fator constante

Reduz a instância do problema pelo **mesmo fator constante** em cada iteração do algoritmo. Na maioria das aplicações, esse fator é igual a dois.

*Diagrama (Levitin): um problema de tamanho $n$ gera um subproblema de tamanho $n/2$, cuja solução é estendida para a solução original.*

**Exemplo:** calcular $a^n$ elevando ao quadrado a potência de expoente metade:

$$f(n) = \begin{cases} \left(a^{n/2}\right)^2 & n \text{ é par e positivo} \\ \left(a^{(n-1)/2}\right)^2 \cdot a & n \text{ é ímpar} \\ 1 & n = 0 \end{cases}$$

Como o expoente cai pela metade a cada passo, o número de multiplicações é $\Theta(\log n)$ - mesma ideia que fundamenta a busca binária.

### Diminuir pelo tamanho de uma variável

O padrão do tamanho da redução **varia de uma iteração para outra** - a instância diminui, mas não por uma quantidade fixa nem por um fator fixo.

**Exemplo clássico:** o algoritmo de Euclides para o máximo divisor comum, baseado em $\gcd(m, n) = \gcd(n, m \bmod n)$:

```text
Algorithm: gcd(m, n)
1  while n > 0 do
2      r ← m mod n;
3      m ← n;
4      n ← r;
5  end
6  return m
```

Traço de execução para $\gcd(270, 192)$:

| $r$ | $m$ | $n$ |
|-----|-----|-----|
| -   | 270 | 192 |
| 78  | 192 | 78  |
| 36  | 78  | 36  |
| 6   | 36  | 6   |
| 0   | 6   | 0   |

Quando $n = 0$, o algoritmo retorna $m = 6$, ou seja, $\gcd(270, 192) = 6$. Note que a redução foi $192 \to 78 \to 36 \to 6 \to 0$: nem constante, nem por fator fixo.

---

## Insertion Sort

**Ideia:** semelhante ao ordenamento de cartas de baralho na mão de um jogador. A mão esquerda começa "vazia" e a mão direita insere uma "carta" de cada vez na posição correta. Ao final, quando todas as "cartas" forem inseridas, elas já estarão ordenadas.

Para encontrar, durante a inserção, a posição correta para um valor, compara-se este valor um a um com as cartas já na mão esquerda (o prefixo já ordenado do vetor), até se encontrar a posição correta.

É um algoritmo de diminuir por uma constante: a cada iteração do laço externo, o subproblema "ordenar os $j$ primeiros elementos" é resolvido estendendo a solução do subproblema de tamanho $j - 1$ (o prefixo já ordenado) com a inserção de $A[j]$.

### Traço de execução

A seguir, o algoritmo é executado passo a passo sobre o vetor $[20, 4, 15, 7, 10]$ (índices 0 a 4). Em cada iteração, $x = A[j]$ é o elemento a inserir e $i$ percorre o prefixo ordenado da direita para a esquerda; enquanto $A[i] > x$, o elemento $A[i]$ é deslocado para a direita (`v[i+1] = v[i]`) e $i$ é decrementado; ao final, $x$ é inserido na posição $i + 1$.

| $j$ | $x$ | Comparações e deslocamentos | Vetor após inserir $x$ |
|-----|-----|------------------------------|------------------------|
| 1 | 4  | $20 > 4$? Sim → desloca 20, $i = -1$ (acabou o vetor) → insere na posição 0 | $[4, 20, 15, 7, 10]$ |
| 2 | 15 | $20 > 15$? Sim → desloca 20, $i = 0$; $4 > 15$? Não → insere na posição 1 | $[4, 15, 20, 7, 10]$ |
| 3 | 7  | $20 > 7$? Sim → desloca 20, $i = 1$; $15 > 7$? Sim → desloca 15, $i = 0$; $4 > 7$? Não → insere na posição 1 | $[4, 7, 15, 20, 10]$ |
| 4 | 10 | $20 > 10$? Sim → desloca 20, $i = 2$; $15 > 10$? Sim → desloca 15, $i = 1$; $7 > 10$? Não → insere na posição 2 | $[4, 7, 10, 15, 20]$ |

Ao final o vetor está ordenado: $[4, 7, 10, 15, 20]$. Repare nos dois modos de terminar o laço interno: ou o índice $i$ "estoura" o início do vetor ($i = -1$, caso do $x = 4$), ou encontra-se um elemento $A[i] \le x$ (demais casos) - em ambos, $x$ entra na posição $i + 1$.

### Algoritmo

```text
Algorithm 1: InsertionSort(A)
input : An list A
output: The elements in A are sorted in increasing order
1  for j ← 1; j < |A|; j++ do
2      x = A[j];
3      i = j − 1;
4      while i ≥ 0 and A[i] > x do
5          A[i+1] = A[i];
6          i−−;
7      end
8      A[i+1] = x;
9  end
```

### Complexidade

**Pior caso.** A comparação $A[i] > x$ é executada o maior número de vezes possível, ou seja, para todo $i = j-1, \ldots, 0$. Como $x = A[j]$, isso acontece se e somente se $A[i] > A[j]$ para $i = j-1, \ldots, 0$. Assim, para a entrada do pior caso, obtemos $A[0] > A[1]$ (para $j = 1$), $A[1] > A[2]$ (para $j = 2$), ..., $A[n-2] > A[n-1]$ (para $j = n-1$) - em outras palavras, a entrada do pior caso é um vetor de valores **estritamente decrescentes** (no pseudocódigo, o último valor de $j$ equivale a $n - 1$, pois $|A| = n$). O número de comparações de chaves para tal entrada é

$$C_{worst}(n) = \sum_{j=1}^{n-1} \sum_{i=0}^{j-1} 1 = \sum_{j=1}^{n-1} j = \frac{(n-1)n}{2} \in \Theta(n^2)$$

**Melhor caso.** A comparação $A[i] > x$ é executada somente **uma vez** em cada iteração do laço mais externo. Isso acontece se e somente se $A[j-1] \le A[j]$ para todo $j = 1, \ldots, n-1$ - em outras palavras, se a lista **já estiver ordenada** em ordem crescente:

$$C_{best}(n) = \sum_{j=1}^{n-1} 1 = n - 1 \in \Theta(n)$$

---

## Busca Binária

Busca em vetor **ordenado** que é o exemplo canônico de diminuir por um fator constante (fator 2): a cada comparação com o elemento do meio, metade do vetor é descartada.

Definições:

- $e$: índice da **primeira** posição do vetor onde o elemento será buscado;
- $d$: índice da **última** posição do vetor onde o elemento será buscado;
- elemento do meio: $m = \lfloor (e + d)/2 \rfloor$.

### Exemplo: procurando o elemento 20

Vetor (índices 0 a 10): $[2, 4, 5, 7, 10, 12, 18, 20, 21, 22, 28]$.

| Iteração | $e$ | $d$ | $m$ | $A[m]$ | Comparações | Ação |
|----------|-----|-----|-----|--------|-------------|------|
| 1 | 0 | 10 | $(0+10)/2 = 5$ | 12 | $12 = 20$? Não; $12 < 20$ | Descarta todos os elementos à esquerda do 12 e o próprio 12 |
| 2 | 6 | 10 | $(6+10)/2 = 8$ | 21 | $21 = 20$? Não; $21 < 20$? Não | Descarta todos os elementos à direita do 21 e o próprio 21 |
| 3 | 6 | 7 | $(6+7)/2 = 6$ | 18 | $18 = 20$? Não; $18 < 20$? Sim | Descarta todos os elementos à esquerda do 18 e o próprio 18 |
| 4 | 7 | 7 | $(7+7)/2 = 7$ | 20 | $20 = 20$? **Sim** | Elemento encontrado |

- Elemento 20 encontrado após **4 iterações**.
- E se o elemento não estivesse no vetor? Também **4 iterações** (o intervalo se esvazia e retorna-se $-1$).
- E se o vetor possuir 1024 elementos? A análise de complexidade abaixo responde: $\log_2 1024 = 10$ iterações no pior caso.

### Algoritmo

```text
Algorithm 2: BinarySearch(A[0..n−1], K)
input : An list A[0..n−1] sorted in ascending order and a search key K
output: An index of the list's element that is equal to K
        or -1 if there is no such element
1   e ← 0;
2   d ← n − 1;
3   while e ≤ d do
4       m ← ⌊(e + d)/2⌋;
5       if K = A[m] then
6           return m
7       else
8           if K < A[m] then
9               d ← m − 1;
10          else
11              e ← m + 1;
12          end
13      end
14  end
15  return −1
```

### Complexidade

Como calcular o número de iterações no pior caso? Sendo $n$ o tamanho do vetor, o vetor é dividido por dois a cada iteração:

- 1ª iteração: $n/2$;
- 2ª iteração: $(n/2)/2 = n/4$;
- 3ª iteração: $(n/4)/2 = n/8$;
- ...
- $k$-ésima iteração: $n/2^k = 1$ - na última iteração restará apenas **um** elemento do vetor a ser comparado.

$k$ é o número de iterações. Para calcular $k$, basta lembrar da definição de logaritmo, $n = b^k \iff \log_b n = k$:

$$\frac{n}{2^k} = 1 \iff n = 2^k \iff k = \log_2 n$$

Portanto a complexidade da busca binária é $\Theta(\log n)$. Para o vetor de 1024 elementos: $k = \log_2 1024 = 10$ iterações.

---

## Mediana

**Problema:** retornar a mediana de um conjunto de números **não ordenados**. A mediana é o número que divide o conjunto no meio, onde todos os números na primeira parte são menores ou iguais à mediana e todos os números na segunda parte são maiores ou iguais à mediana.

*Figura: no conjunto ordenado $[1, 3, 3, 6, 7, 8, 9]$ (tamanho ímpar), a mediana é o elemento central 6; no conjunto $[1, 2, 3, 4, 5, 6, 8, 9]$ (tamanho par), os dois elementos centrais 4 e 5 ficam destacados.*

### Força bruta

Ordenar o conjunto de dados e pegar o elemento que fica no meio - usando um bom algoritmo de ordenação, é claro (MergeSort, por exemplo). Complexidade: $\Theta(n \log n)$.

### Diminuir e conquistar

Para encontrar a mediana **não é necessário ordenar** todo o conjunto - basta **reorganizá-lo** em torno de um elemento especial:

*Diagrama (Levitin): o vetor com pivô $p$ na frente é reorganizado na forma* `[ all are ≤ p | p | all are ≥ p ]`.

- A reorganização é feita iterativamente, até que as duas partes tenham o tamanho adequado (para a mediana, o mesmo tamanho);
- $p$ é chamado de **pivô**.

Essa é uma instância de diminuir pelo tamanho de uma variável: após cada partição, continua-se em apenas um dos lados, cujo tamanho depende de onde o pivô caiu.

### Partição de Lomuto

A *Lomuto partition* varre o subvetor mantendo dois índices:

- $s$ é a posição do **último item menor que $p$**;
- $i$ é a posição do **primeiro item a ser visitado**.

Regra de varredura, para cada elemento visitado:

- se o elemento na posição $i$ é **maior ou igual** a $p$, basta incrementar $i$;
- caso contrário (elemento menor que $p$), deve-se **trocar** o elemento que está na posição $i$ com o que está na posição $s + 1$ e incrementar $s$.

*Diagrama (Levitin): (a) durante a varredura o subvetor $A[l..r]$ tem o layout* `[ p | < p ... s | ≥ p ... | i → ? ... r ]`*; (b) ao fim da varredura resta* `[ p | < p ... s | ≥ p ... r ]`*; (c) após trocar $p$ (posição $l$) com a posição $s$, obtém-se* `[ < p | p (em s) | ≥ p ]`.

Função auxiliar de troca:

```text
Algorithm 3: Swap(A, i, j)
input : An list A and two positions i and j
output: The value in position i is stored in position j and vice-versa
1  t ← A[i];
2  A[i] ← A[j];
3  A[j] ← t;
```

Algoritmo de partição:

```text
Algorithm 4: LomutoPartition(A, l, r)
input : An subarray A[l..r] of array A[0..n−1], defined by its
        left and right indices l and r (l ≤ r)
output: Partition of A[l..r] and the new position of the pivot
1   p ← A[l];
2   s ← l;
3   for i ← l + 1; i ≤ r; i++ do
4       if A[i] < p then
5           s ← s + 1;
6           Swap(A, s, i);
7       end
8   end
9   Swap(A, l, s);
10  return s
```

O retorno $s$ é a posição final do pivô: tudo à esquerda de $s$ é menor que $p$ e tudo à direita é maior ou igual a $p$.

### QuickSelect

O QuickSelect permite retornar o **$k$-ésimo menor elemento** de uma sequência desordenada - chamada `QuickSelect(A[0..n−1], k)`. Ele também permite calcular a mediana, utilizando como parâmetro $k = (|L| + 1)/2$.

```text
Algorithm 5: QuickSelect(A, l, r, k)
input : Subarray A[l..r] of array A[0..n−1] of orderable elements
        and integer k
output: The value of kth smallest element in A[l..r]
1   s ← LomutoPartition(A, l, r);
2   if s = k − 1 then
3       return A[s]
4   else
5       if s > k − 1 then
6           return QuickSelect(A, l, s − 1, k)
7       else
8           return QuickSelect(A, s + 1, r, k)
9       end
10  end
```

A comparação com $k - 1$ existe porque o vetor é indexado a partir de 0: o $k$-ésimo menor elemento, quando o vetor está particionado corretamente, ocupa o índice $k - 1$. Se o pivô caiu exatamente aí, acabou; se caiu depois, o alvo está no lado esquerdo; senão, no lado direito - e apenas **um** dos lados é visitado.

### Complexidade do QuickSelect

**Melhor caso.** Particionar um vetor de $n$ elementos sempre requer $n - 1$ comparações de chaves. Se a partição produzir a divisão que resolve o problema de seleção sem exigir mais iterações, então:

$$C_{best}(n) = n - 1 \in \Theta(n)$$

**Pior caso.** Infelizmente, o algoritmo pode produzir uma partição extremamente **desbalanceada**, com uma parte vazia e a outra contendo $n - 1$ elementos. No pior caso, isso pode acontecer em cada uma das $n - 1$ iterações. Para um exemplo específico da entrada do pior caso, considere $k = n$ e um vetor estritamente **crescente** (o pivô $A[l]$ é sempre o menor elemento e a partição deixa todo o resto de um lado só). Sendo assim:

$$C_{worst}(n) = (n-1) + (n-2) + \dots + 1 = \frac{(n-1)n}{2} \in \Theta(n^2)$$

**Caso médio.** Felizmente, uma análise matemática cuidadosa mostra que a eficiência do caso **médio é linear**. De fato, os cientistas da computação descobriram uma maneira mais sofisticada de escolher o pivô no QuickSelect que garante tempo linear **mesmo no pior caso** (o algoritmo da mediana das medianas, [Blo73]), mas ela é complicada demais para ser recomendada em aplicações práticas.

---

## Resumo de complexidades

| Problema | Algoritmo | Variação de diminuir e conquistar | Melhor caso | Pior caso |
|----------|-----------|-----------------------------------|-------------|-----------|
| Potência $a^n$ | $a^n = a^{n-1} \cdot a$ | Por constante (1) | $\Theta(n)$ | $\Theta(n)$ |
| Potência $a^n$ | Quadrado de $a^{n/2}$ | Por fator constante (2) | $\Theta(\log n)$ | $\Theta(\log n)$ |
| MDC | Euclides | Tamanho de variável | - | $O(\log n)$ |
| Ordenação | Insertion Sort | Por constante (1) | $\Theta(n)$ | $\Theta(n^2)$ |
| Busca em vetor ordenado | Busca Binária | Por fator constante (2) | $\Theta(1)$ | $\Theta(\log n)$ |
| Mediana (força bruta) | Ordenar + meio | - | $\Theta(n \log n)$ | $\Theta(n \log n)$ |
| $k$-ésimo menor / mediana | QuickSelect | Tamanho de variável | $\Theta(n)$ | $\Theta(n^2)$ (médio: $\Theta(n)$) |

---

## Referências

- LEVITIN, A. **Introduction to The Design and Analysis of Algorithms**. 3ª edição, Pearson, 2012.
- CORMEN, T. H.; LEISERSON, C. E.; RIVEST, R. L.; STEIN, C. **Algoritmos**. 3ª edição, Elsevier, 2012.
