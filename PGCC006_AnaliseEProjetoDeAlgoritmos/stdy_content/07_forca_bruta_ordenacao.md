# Força Bruta: Ordenação

> Algoritmos de ordenação por força bruta: Selection Sort e Bubble Sort. Antes deles, quatro definições fundamentais do estudo de ordenação - chave e dados satélite, memória *in place* vs. *not in place*, laço interno vs. externo e critério de parada - e a motivação de por que ordenar é um problema central em algoritmos.

## Conceitos preliminares

### Chave e dados satélite

O problema de ordenação é: dada uma sequência de registros (itens), retornar a sequência ordenada. Na prática, cada registro é composto por uma **chave** (*key*) e pelos **dados satélites** - e a ordenação é feita em relação à chave; todos os dados do registro movem juntos com ela.

Quando os dados satélites são grandes, mover o registro inteiro a cada troca fica caro. Nesse caso a ordenação deve ser feita apenas em relação à chave, usando **ponteiros** para os registros (move-se o ponteiro, não o bloco de dados).

Exemplo com registros de pessoas, em que `Key` é a chave e as colunas `C1..C5` são os dados satélites:

| Key | C1 | C2 | C3 | C4 | C5 |
|-----|---------|--------|--------|--------|--------|
| 1 | "nome1" | "cpf1" | "end1" | "tel1" | "sal1" |
| 2 | "nome2" | "cpf2" | "end2" | "tel2" | "sal2" |
| 3 | "nome3" | "cpf3" | "end3" | "tel3" | "sal3" |
| 4 | "nome4" | "cpf4" | "end4" | "tel4" | "sal4" |
| 5 | "nome5" | "cpf5" | "end5" | "tel5" | "sal5" |

### Memória *in place* vs. *not in place*

- ***In place* (no local)**: o algoritmo utiliza apenas a memória disponível para armazenar os dados (ex.: a própria lista), ou, além dela, apenas uma quantidade **fixa (constante)** de memória extra - $O(1)$ de espaço auxiliar.
- ***Not in place* (requer espaço extra)**: além da memória que armazena os dados, o algoritmo usa uma quantidade de memória que **cresce proporcionalmente ao tamanho da lista** (ex.: um vetor auxiliar de tamanho $n$, como no Merge Sort clássico).

### Laços: *inner* vs. *outer loop*

Em algoritmos com laços aninhados, distinguimos o ***outer loop*** (laço externo) do ***inner loop*** (laço interno). O laço interno é executado por completo a cada iteração do externo - por isso é ele que normalmente domina o custo do algoritmo.

O algoritmo `UniqueElements` ilustra bem a distinção, em que o `for` de $i$ é o laço externo e o `for` de $j$ é o laço interno:

```text
Algorithm: UniqueElements(A)
1  for i ← 0; i < n − 1; i++ do        // laço externo
2      for j ← i + 1; j < n; j++ do    // laço interno
3          if A[i] = A[j] then
4              return false
5          end
6      end
7  end
8  return true
```

### Critério de parada

Um **critério de parada** é uma condição que permite um algoritmo terminar:

- Pode ser um certo número de objetivos (gerações ou iterações), permitindo retornar um resultado **satisfatório** (comum em heurísticas e algoritmos evolutivos);
- Pode ser uma condição que permite o algoritmo terminar **mais cedo que o previsto, retornando o resultado correto** - é este o caso da melhoria do Bubble Sort vista adiante.

---

## Por que ordenar?

Muitos consideram a ordenação um **problema fundamental** do estudo de algoritmos. Por quê?

- **Muitas aplicações precisam dos dados ordenados.** Ex.: ordem alfabética, ordem de notas, ordem de salário.
- **Muitos algoritmos utilizam ordenação como sub-rotina.** Ex.: retornar os $k$ maiores salários, busca binária (que exige vetor ordenado).
- **Muitas técnicas importantes estão presentes nos vários algoritmos de ordenação.** Ex.: *merge*, uso de *heap*, critério de parada, ...
- **Muitos problemas de engenharia surgem na ordenação.** Ex.: chave vs. dados satélites e o uso consciente da memória.

---

## Função auxiliar: Swap

Os dois algoritmos a seguir usam a mesma função auxiliar de troca, que armazena o valor da posição $i$ na posição $j$ e vice-versa em tempo $O(1)$:

```text
Algorithm: Swap(A, i, j)
input : An list A and two positions i and j
output: The value in position i is stored in position j and vice-versa
1  t ← A[i];
2  A[i] ← A[j];
3  A[j] ← t;
```

---

## Bubble Sort

O **Bubble Sort** é um algoritmo de ordenação **força bruta**. Ele percorre os dados $n$ vezes, trocando pares de itens adjacentes: checa pares de valores e vai "borbulhando" (*bubbling*) o maior para o final. Ao fim de cada passada, o maior elemento da região não ordenada chega à sua posição final, e o **limite** da região a ordenar recua uma posição.

### Traço de execução

Primeira passada sobre o vetor `[4, 8, 6, 9, 2, 3, 1]` (o `limite` está após a última posição):

```text
[4, 8, 6, 9, 2, 3, 1]   compara 4 e 8  → não troca
[4, 8, 6, 9, 2, 3, 1]   compara 8 e 6  → troca
[4, 6, 8, 9, 2, 3, 1]   compara 8 e 9  → não troca
[4, 6, 8, 9, 2, 3, 1]   compara 9 e 2  → troca
[4, 6, 8, 2, 9, 3, 1]   compara 9 e 3  → troca
[4, 6, 8, 2, 3, 9, 1]   compara 9 e 1  → troca
[4, 6, 8, 2, 3, 1, 9]   fim da passada: 9 na posição final; limite recua
```

Nas passadas seguintes o processo se repete apenas até o novo limite, levando o próximo maior elemento (8, depois 6, ...) para a sua posição.

### Pseudocódigo

```text
Algorithm: BubbleSort(A)
input : An list A
output: The elements in A are sorted in increasing order
1  for i ← 0; i < |A| − 1; i++ do
2      for j ← 0; j < |A| − i − 1; j++ do
3          if A[j] > A[j+1] then
4              Swap(A, j, j+1)
5          end
6      end
7  end
```

Complexidade: $\Theta(n^2)$. O laço interno executa $|A| - i - 1$ comparações na iteração $i$ do laço externo, logo o total de comparações é

$$
\begin{aligned}
C(n) &= \sum_{i=0}^{n-2} (n - i - 1) \\
     &= (n-1) + (n-2) + \dots + 1 \\
     &= \frac{n(n-1)}{2} \in \Theta(n^2)
\end{aligned}
$$

Como esse número de comparações não depende dos dados (o algoritmo sempre completa todas as passadas), o custo é $\Theta(n^2)$ no melhor, no médio e no pior caso. O algoritmo é *in place*: só usa a variável temporária do `Swap` além do próprio vetor.

### Melhorando o critério de parada

Observação-chave: **se o algoritmo chegar ao final do laço interno sem fazer nenhum swap, pode parar** - o vetor já está ordenado e as passadas restantes seriam trabalho inútil. Basta manter uma *flag* que registra se houve troca na passada:

```text
Algorithm: BubbleSort(A)          // com critério de parada
1  for i ← 0; i < |A| − 1; i++ do
2      trocou ← false
3      for j ← 0; j < |A| − i − 1; j++ do
4          if A[j] > A[j+1] then
5              Swap(A, j, j+1)
6              trocou ← true
7          end
8      end
9      if trocou = false then break   // nenhuma troca: já está ordenado
10 end
```

A complexidade de pior caso continua $\Theta(n^2)$ (vetor em ordem decrescente ainda exige todas as passadas), mas o melhor caso - vetor já ordenado - cai para $\Theta(n)$: uma única passada sem trocas encerra o algoritmo. É um exemplo do segundo tipo de critério de parada: terminar mais cedo que o previsto retornando o resultado **correto**.

---

## Selection Sort

**Ideia:** o algoritmo de ordenação por seleção é baseado na ideia de escolher o **menor** elemento do vetor, depois o segundo menor, depois o terceiro menor e assim por diante, posicionando cada um no início da região ainda não ordenada.

Nesta versão, compara-se o elemento da posição $i$ com os elementos das posições de $i+1$ até $n-1$. Sempre que achar um elemento **menor**, troca-o com o elemento da posição $i$.

### Traço de execução

Vetor inicial `[20, 4, 15, 7, 10]` (índices de 0 a 4):

| $i$ | $j$ | Comparação $A[j] < A[i]$ | Troca? | Vetor após o passo |
|-----|-----|--------------------------|--------|--------------------|
| 0 | 1 | $4 < 20$? | Sim | `[4, 20, 15, 7, 10]` |
| 0 | 2 | $15 < 4$? | Não | `[4, 20, 15, 7, 10]` |
| 0 | 3 | $7 < 4$? | Não | `[4, 20, 15, 7, 10]` |
| 0 | 4 | $10 < 4$? | Não | `[4, 20, 15, 7, 10]` |
| 1 | 2 | $15 < 20$? | Sim | `[4, 15, 20, 7, 10]` |
| 1 | 3 | $7 < 15$? | Sim | `[4, 7, 20, 15, 10]` |
| 1 | 4 | $10 < 7$? | Não | `[4, 7, 20, 15, 10]` |
| 2 | 3 | $15 < 20$? | Sim | `[4, 7, 15, 20, 10]` |
| 2 | 4 | $10 < 15$? | Sim | `[4, 7, 10, 20, 15]` |
| 3 | 4 | $15 < 20$? | Sim | `[4, 7, 10, 15, 20]` |

Ao final de cada valor de $i$, a posição $i$ contém o $(i+1)$-ésimo menor elemento; o vetor termina ordenado: `[4, 7, 10, 15, 20]`.

### Pseudocódigo

```text
Algorithm: SelectionSort(A)
input : An list A
output: The elements in A are sorted in increasing order
1  for i ← 0; i < |A| − 1; i++ do
2      for j ← i + 1; j < |A|; j++ do
3          if A[j] < A[i] then
4              Swap(A, i, j)
5          end
6      end
7  end
```

Complexidade: $\Theta(n^2)$, pelo mesmo somatório do Bubble Sort - o laço interno faz $n - i - 1$ comparações para cada $i$, totalizando $\frac{n(n-1)}{2}$ comparações independentemente da entrada. Também é *in place*.

### Uma versão um pouco melhor

O defeito da versão acima é que ela pode fazer **várias trocas por iteração** do laço externo (toda vez que encontra um elemento menor). A versão melhorada apenas **memoriza o índice do menor** elemento durante a varredura e faz **uma única troca** ao final de cada iteração do laço externo:

```text
Algorithm: SelectionSort2(A)
input : An list A
output: The elements in A are sorted in increasing order
1  for i ← 0; i < |A| − 1; i++ do
2      min ← i;
3      for j ← i + 1; j < |A|; j++ do
4          if A[j] < A[min] then
5              min ← j;
6          end
7      end
8      Swap(A, i, min);
9  end
```

Complexidade: continua $\Theta(n^2)$ em comparações, mas o número de trocas cai para no máximo $n - 1$ - exatamente uma por iteração do laço externo. Esse é o Selection Sort "clássico" da literatura, e essa economia de trocas importa quando mover registros é caro (dados satélites grandes).

---

## Conclusão

- Estudar algoritmos de ordenação é importante: o tema inclui várias técnicas importantes, estudadas e refinadas por anos.
- Novas definições apresentadas: **chave e dados satélites**, ***inner*/*outer loop***, **critério de parada** e ***in place* vs. *not in place***.
- Algoritmos de ordenação força bruta vistos:

| Algoritmo | Complexidade | Memória | Observações |
|-----------|--------------|---------|-------------|
| Selection Sort | $\Theta(n^2)$ | *in place* | versão melhorada faz no máximo $n-1$ trocas |
| Bubble Sort | $\Theta(n^2)$ | *in place* | com critério de parada, melhor caso $\Theta(n)$ |

---

## Referências

- CORMEN, T. H.; LEISERSON, C. E.; RIVEST, R. L.; STEIN, C. **Algoritmos**. 3ª edição, Elsevier, 2012.
- LEVITIN, A. **Introduction to The Design and Analysis of Algorithms**. 3ª edição, Pearson, 2012.
