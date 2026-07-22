# Transformar e Conquistar

> Técnica de projeto em que a instância do problema é primeiro **transformada** (pré-ordenação, mudança de representação) para depois ser resolvida com mais facilidade. Cobre pré-ordenação (unicidade, moda, busca), árvore binária em array, heap (max-heap), fila de prioridade e o HeapSort.

## A técnica transformar e conquistar

A técnica *transform and conquer* trabalha em duas etapas:

1. **Transformação**: a instância do problema é transformada para poder ficar mais facilmente resolvida;
2. **Conquista**: o problema é resolvido sobre a instância transformada.

Razões para transformar:

- **Mudar a representação** dos dados para uma forma mais conveniente (ex.: lista desordenada → heap);
- **Reduzir o problema** para uma forma para a qual já existe um algoritmo capaz de resolvê-lo.

---

## Pré-ordenação

Muitos algoritmos podem ser mais facilmente resolvidos se os dados estiverem ordenados. A ressalva é econômica: é preciso verificar *a priori* se o custo para ordenar os dados compensa em relação a resolver o problema diretamente.

Exemplos clássicos:

- Identificar elementos únicos;
- Computar a moda de uma lista de números;
- Encontrar elemento em uma lista.

### Identificar elementos únicos

O problema da unicidade de elementos (*element uniqueness*) por força bruta exige comparar todos os pares, custando $\Theta(n^2)$. Com pré-ordenação, elementos iguais ficam adjacentes, e basta uma varredura comparando vizinhos:

```text
ALGORITHM PresortElementUniqueness(A[0..n-1])
// Solves the element uniqueness problem by sorting the array first
// Input: An array A[0..n-1] of orderable elements
// Output: Returns "true" if A has no equal elements, "false" otherwise
sort the array A
for i ← 0 to n-2 do
    if A[i] = A[i+1] return false
return true
```

A complexidade soma o custo da ordenação com o da varredura:

$$
\begin{aligned}
T(n) &= T_{sort}(n) + T_{scan}(n) \\
T(n) &\in \Theta(n \log n) + \Theta(n) \\
T(n) &\in \Theta(n \log n)
\end{aligned}
$$

### Computar a moda de uma lista de números

A **moda** é o termo mais frequente da lista. Exemplo: na sequência `5 1 5 7 6 5 7`, a moda é $5$ (aparece 3 vezes).

**Abordagem 1 - força bruta.** O laço externo seleciona cada elemento da sequência; o laço interno percorre a sequência inteira novamente, contando quantas vezes esse elemento específico aparece. O processo de contagem é repetido para cada um dos $n$ elementos, atualizando qual deles teve a maior frequência até o final.

```text
Algoritmo 1: ModeBruteForce(A)
entrada: um array A contendo n elementos
saída  : o elemento que mais se repete na lista (a moda)

n ← length(A)
mode ← A[0]
maxFrequency ← 0
for i ← 0; i ≤ n-1; i++ do
    currentCount ← 0
    for j ← 0; j ≤ n-1; j++ do
        if A[i] == A[j] then
            currentCount ← currentCount + 1
    end
    if currentCount > maxFrequency then
        maxFrequency ← currentCount
        mode ← A[i]
end
return mode
```

Complexidade: dois laços aninhados de $n$ iterações, logo $\Theta(n^2)$.

**Abordagem 2 - estrutura auxiliar eficiente (tabela hash).** A estrutura de dados auxiliar armazena todos os itens distintos e sua frequência. Para a sequência `5 1 5 7 6 5 7` a tabela final fica:

| chave | frequência |
|-------|------------|
| 5     | 3          |
| 1     | 1          |
| 7     | 2          |
| 6     | 1          |

```text
Algoritmo 2: ModeSpaceTimeTradeoff(A)
entrada: um array A contendo n elementos
saída  : o elemento que mais se repete na lista (a moda)

n ← length(A)
hashTable ← CreateEmptyHashTable()
mode ← A[0]
maxFrequency ← 0
for i ← 0; i ≤ n-1; i++ do
    currentElement ← A[i]
    if hashTable.containsKey(currentElement) then
        hashTable[currentElement] ← hashTable[currentElement] + 1
    else
        hashTable[currentElement] ← 1
    end
    if hashTable[currentElement] > maxFrequency then
        maxFrequency ← hashTable[currentElement]
        mode ← currentElement
    end
end
return mode
```

Como o custo para inserir ou buscar na hash é $1$ (constante), uma única passada resolve o problema: $\Theta(n)$.

Essa estratégia é tecnicamente chamada de **Troca de Espaço por Tempo** (*Space-Time Tradeoff*), e não mais força bruta pura. Desvantagem: aumento do uso de memória (a tabela pode guardar até $n$ itens distintos).

**Abordagem 3 - pré-ordenação.** Ordenam-se os itens e percorre-se a lista, mantendo a frequência da maior sequência de valores iguais (*run*) vista até o momento:

```text
ALGORITHM PresortMode(A[0..n-1])
// Computes the mode of an array by sorting it first
// Input: An array A[0..n-1] of orderable elements
// Output: The array's mode
sort the array A
i ← 0                      // current run begins at position i
modefrequency ← 0          // highest frequency seen so far
while i ≤ n-1 do
    runlength ← 1;  runvalue ← A[i]
    while i + runlength ≤ n-1 and A[i + runlength] = runvalue
        runlength ← runlength + 1
    if runlength > modefrequency
        modefrequency ← runlength;  modevalue ← runvalue
    i ← i + runlength
return modevalue
```

A ordenação custa $\Theta(n \log n)$ e a varredura custa $\Theta(n)$:

$$
\begin{aligned}
T(n) &\in \Theta(n \log n) + \Theta(n) \\
T(n) &\in \Theta(n \log n)
\end{aligned}
$$

Comparando as três abordagens da moda:

| Abordagem | Complexidade de tempo | Observação |
|-----------|----------------------|------------|
| Força bruta | $\Theta(n^2)$ | sem custo extra de memória |
| Hash (space-time tradeoff) | $\Theta(n)$ | usa memória extra |
| Pré-ordenação | $\Theta(n \log n)$ | melhor que força bruta, *in place* se o sort for |

### Encontrar elemento em uma lista

- **Busca sequencial**: não exige ordenação e custa $\Theta(n)$.
- **Busca binária**: exige o array ordenado. Considerando o custo de ordenar primeiro:

$$
\begin{aligned}
T(n) &= T_{sort}(n) + T_{scan}(n) \\
T(n) &\in \Theta(n \log n) + \Theta(\log n) \\
T(n) &\in \Theta(n \log n)
\end{aligned}
$$

A pergunta natural - *quando usar busca sequencial e busca binária?* - é respondida na seção de Exercícios: o que decide é quantas buscas serão feitas sobre os mesmos dados.

---

## Árvore binária e representação em array

*Figura: árvore binária com raiz 24 (nível 0); filhos 10 e 32 (nível 1); 10 tem filhos 5 e 12, e 32 tem filhos 29 e 35 (nível 2, nós-folha). A árvore se divide em sub-árvore esquerda (raiz 10) e sub-árvore direita (raiz 32); 5 e 12 são nós-filhos de 10, e 29 e 35 são nós-filhos de 32.*

Uma árvore binária pode ser armazenada guardando os elementos dos nós diretamente em um array. Essa representação é **mais eficiente** (sem ponteiros, boa localidade de memória), mas pode **ocupar mais espaço** (posições vazias quando a árvore não é completa).

O mapeamento de posições, para um nó na posição $f(n)$ do array:

- Raiz $R$: $f(R) = 0$;
- Filho esquerdo $E$ de um nó $n$: $f(E) = 2 \cdot f(n) + 1$;
- Filho direito $D$ de um nó $n$: $f(D) = 2 \cdot f(n) + 2$;
- Pai $P$ de um nó $n$: $f(P) = \lfloor (f(n) - 1)/2 \rfloor$ (divisão inteira).

Exemplo (árvore cheia): raiz 4, filhos 6 e 8; 6 tem filhos 2 e 9; 8 tem filhos 3 e 1.

| $i$   | 0 | 1 | 2 | 3 | 4 | 5 | 6 |
|-------|---|---|---|---|---|---|---|
| Valor | 4 | 6 | 8 | 2 | 9 | 3 | 1 |

Se a árvore não é cheia (6 tem apenas o filho esquerdo 2; 8 tem apenas o filho direito 1), algumas posições podem ficar vazias:

| $i$   | 0 | 1 | 2 | 3 | 4 | 5 | 6 |
|-------|---|---|---|---|---|---|---|
| Valor | 4 | 6 | 8 | 2 | - | - | 1 |

---

## Heap (Max-Heap)

Definição (**MAX-HEAP**, ou simplesmente *heap*):

- O **maior** elemento fica no topo e é sempre ele que é removido;
- É uma **árvore binária completa**, exceto os últimos nós (preenchida da direita para esquerda apenas no último nível - isto é, o último nível pode estar incompleto, faltando nós da direita para a esquerda);
- Os elementos são armazenados em um **array** (usando o mapeamento da seção anterior);
- Os elementos seguem a seguinte ordem: para cada nó $v$, diferente da raiz, o valor armazenado em $v$ é **menor ou igual** ao valor armazenado no nó pai;
- É muito útil para implementar **fila com prioridade**.

Também existe o **MIN-HEAP**: o menor fica no topo e sempre se remove o menor.

*Figura: exemplo de árvore binária completa - raiz 7, filhos 8 e 9, folhas 3, 4, 6 e 5 (completa, mas sem a propriedade de heap). Exemplo de heap - raiz 8, filhos 5 e 7, folhas 3, 4 e 6: os valores diminuem ao descer os níveis, e o último nível cresce da esquerda para a direita.*

### Inserção

Regra: **insere na última posição vazia** do array (mantendo a árvore completa) e depois **recupera as propriedades da heap**, subindo o elemento enquanto ele for maior que o pai (*sift-up*).

Exemplo - inserindo o valor 9 na heap `[8, 5, 7, 3, 4, 6]`:

| passo | ação | array |
|-------|------|-------|
| 0 | heap inicial | `8 5 7 3 4 6` |
| 1 | insere 9 na última posição vazia ($i = 6$, filho direito de 7) | `8 5 7 3 4 6 9` |
| 2 | 9 > pai 7 ($i = 2$): troca | `8 5 9 3 4 6 7` |
| 3 | 9 > pai 8 ($i = 0$): troca | `9 5 8 3 4 6 7` |

### Remoção

Regra: **sempre remove o item que está no topo** (o maior); **move o conteúdo do último para o seu lugar** e depois recupera as propriedades da heap, descendo o elemento trocando-o com o maior filho (*sift-down*).

Exemplo - removendo da heap `[9, 5, 8, 3, 4, 6, 7]`:

| passo | ação | array |
|-------|------|-------|
| 0 | heap inicial | `9 5 8 3 4 6 7` |
| 1 | remove 9 do topo e move o último (7) para o topo | `7 5 8 3 4 6` |
| 2 | 7 < maior filho 8 ($i = 2$): troca | `8 5 7 3 4 6` |

---

## Fila de prioridade

É uma estrutura de dados com duas operações básicas:

- Inserir um novo elemento;
- Remover o elemento com maior **chave** (prioridade).

Casos extremos conhecidos:

- Uma **pilha** é como uma fila de prioridades em que o elemento com maior chave é sempre o **último** inserido (LIFO);
- Uma **fila** é como uma fila de prioridades em que o elemento com maior chave é sempre o **primeiro** inserido (FIFO).

> A fila de prioridades entra na categoria de **Mudança de Representação**. Em vez de guardarmos os dados em uma lista comum e desordenada, nós os transformamos em uma estrutura chamada **Heap**, que é a implementação padrão e mais eficiente de uma fila de prioridades.

Interface típica:

- `add()` - adiciona um item e reorganiza a fila para o maior ficar no topo;
- `remove()` - remove o item com maior valor e reorganiza a fila para o maior ficar no topo;
- `peek()` - retorna o item com maior valor sem removê-lo;
- `isEmpty()` - retorna `true` se estiver vazia;
- `size()` - retorna a quantidade de elementos armazenados.

### Análise

Com a heap como implementação, os custos são:

| Operação | Complexidade |
|----------|--------------|
| Add      | $\Theta(\log n)$ |
| Remove   | $\Theta(\log n)$ |
| Peek     | $\Theta(1)$ |
| isEmpty  | $\Theta(1)$ |
| Size     | $\Theta(1)$ |

`add` e `remove` custam $\Theta(\log n)$ porque o sift-up/sift-down percorre no máximo a altura da heap, que é sempre $\log n$ (árvore completa).

### Ordenando um array utilizando fila de prioridade

Ideia: despejar todos os elementos numa fila de prioridade e removê-los em ordem decrescente, preenchendo o array de trás para frente.

```text
Algoritmo 5: heapSortPriority(A)
if |A| > 1 then
    Q ← heap()
    for e ∈ A do
        Q.add(e)              // laço completo: Θ(n log n)
    end
    for i ← |A|-1; i ≥ 0; i-- do
        A[i] ← Q.remove()     // laço completo: Θ(n log n)
    end
end
```

Cada laço executa $n$ operações de custo $\Theta(\log n)$, logo $T(n) \in \Theta(n \log n)$.

Esse algoritmo é *in place* ou *not in place*? **Not in place!** - ele usa a fila $Q$ como estrutura auxiliar com $n$ elementos.

---

## HeapSort

Algoritmo de ordenação que utiliza uma MAX-HEAP **diretamente sobre o array de entrada**:

- É *in place*;
- Custa $\Theta(n \log n)$.

Estrutura do algoritmo:

1. Faz com que os dados do array respeitem as propriedades de uma heap (construção);
2. Remove do topo, inserindo no final do array (a região ordenada cresce do fim para o começo).

Funções auxiliares: `MaxHeapify` e `BuildMaxHeapify`.

### MaxHeapify

Premissa: dado que as sub-árvores do lado esquerdo e direito de um nó $n$ **já respeitam** as propriedades de uma heap:

- A função `maxHeapify` aplicada ao nó $n$ faz com que a árvore com raiz $n$ respeite as propriedades de uma heap;
- Esta função é parte da rotina de remoção e é aplicada quando o menor nó do array vai para o topo.

*Figura: árvore com raiz 7, filhos 5 e 8, folhas 3, 4 e 6. As duas sub-árvores (raízes 5 e 8) atendem às propriedades da heap, mas a raiz 7 < 8 não atende. Após trocar 7 com o maior filho (8), a árvore 8; 5, 7; 3, 4, 6 atende às propriedades da heap.*

Versão iterativa e versão recursiva:

```text
Algoritmo 1: maxHeapify(A, n, s)
c ← max(A, n*2+1, n*2+2)
while c < s and A[n] < A[c] do
    Swap(A, n, c)
    n ← c
    c ← max(A, n*2+1, n*2+2)
end

Algoritmo 2: maxHeapifyRec(A, n, s)
c ← max(A, n*2+1, n*2+2)
if c < s and A[n] < A[c] then
    Swap(A, n, c)
    maxHeapifyRec(A, c, s)
```

Onde:

- $n$ é a posição do nó a ser avaliado;
- $s$ é a quantidade de itens do vetor (tamanho lógico da heap);
- $c$ é a posição do filho de $n$ que tem maior valor (`max(A, i, j)` devolve o índice do maior entre os dois filhos, respeitando o limite $s$).

O nó desce trocando com o maior filho até que seja maior ou igual aos filhos, ou vire folha. Custo proporcional à altura: $O(\log n)$.

### BuildMaxHeapify

Constrói a heap aplicando `maxHeapify` em todos os nós do penúltimo nível, depois nos nós do antepenúltimo nível, até chegar no nível 0. Inicia no **pai do último nó**, posição $\lfloor (size-1)/2 \rfloor$, e vai até o **zero** (raiz) - folhas já são heaps triviais e não precisam ser processadas.

```text
Algoritmo 3: buildMaxHeapify(A, s)
for n ← (s-1)/2; n ≥ 0; n-- do
    maxHeapify(A, n, s)
end
```

Traço de execução - construindo a max-heap a partir de `[3, 8, 5, 9, 4, 6]` ($s = 6$; pai do último nó: $\lfloor (6-1)/2 \rfloor = 2$):

| $n$ | situação | ação | array resultante |
|-----|----------|------|------------------|
| 2 | nó 5 tem filho 6 ($i = 5$) | $5 < 6$: troca | `3 8 6 9 4 5` |
| 1 | nó 8 tem filhos 9 e 4 | $8 < 9$: troca | `3 9 6 8 4 5` |
| 0 | nó 3 tem filhos 9 e 6 | $3 < 9$: troca; 3 desce para $i = 1$, filhos 8 e 4: $3 < 8$: troca | `9 8 6 3 4 5` |

Resultado: `[9, 8, 6, 3, 4, 5]` é uma max-heap.

### Algoritmo heapSort e traço de execução

Constrói a heap, depois vai retirando do topo e inserindo no final: a cada iteração o maior elemento (topo) é trocado com a última posição da região ainda não ordenada, a heap encolhe em 1, e `maxHeapify` restaura a propriedade no topo.

```text
Algoritmo 4: heapSort(A)
buildMaxHeapify(A, |A|)
for s ← |A|-1; s > 0; s-- do
    Swap(A, 0, s)
    maxHeapify(A, 0, s)
end
```

Traço completo para `A = [3, 8, 5, 9, 4, 6]` (após `buildMaxHeapify`: `[9, 8, 6, 3, 4, 5]`; a parte entre colchetes é a região já ordenada no final do array):

| $s$ | após `Swap(A, 0, s)` | após `maxHeapify(A, 0, s)` |
|-----|----------------------|----------------------------|
| 5 | `5 8 6 3 4 [9]` | `8 5 6 3 4 [9]` |
| 4 | `4 5 6 3 [8 9]` | `6 5 4 3 [8 9]` |
| 3 | `3 5 4 [6 8 9]` | `5 3 4 [6 8 9]` |
| 2 | `4 3 [5 6 8 9]` | `4 3 [5 6 8 9]` (já é heap) |
| 1 | `3 [4 5 6 8 9]` | `3 [4 5 6 8 9]` |

Array final ordenado: `[3, 4, 5, 6, 8, 9]`.

### Complexidade

Decompondo o `heapSort`:

- `buildMaxHeapify(A, |A|)`: $\Theta(n \log n)$ (análise simples; uma análise mais fina mostra que a construção é $O(n)$, mas o limite $\Theta(n \log n)$ basta para a conclusão);
- Laço com $n - 1$ iterações de `Swap` + `maxHeapify`: $\Theta(n \log n)$.

$$T(n) \in \Theta(n \log n)$$

Qual é a complexidade no melhor e no pior caso? $\Theta(n \log n)$ **no melhor e no pior caso**! Isso acontece porque a altura do heap é sempre $\log n$, e realizamos a extração para os $n$ elementos. Ele não tem crise do pior caso como o Quicksort.

Esse algoritmo é *in place* ou *not in place*? ***In place!*** - toda a manipulação acontece dentro do próprio array de entrada.

| Algoritmo | Complexidade | *In place*? |
|-----------|--------------|-------------|
| heapSortPriority (fila de prioridade auxiliar) | $\Theta(n \log n)$ | não |
| heapSort (heap sobre o próprio array) | $\Theta(n \log n)$ melhor e pior caso | sim |

---

## Exercícios

### Questão 1

Quando usar busca sequencial e quando usar busca binária?

**Resolução:** o critério é o número de buscas a realizar sobre os mesmos dados, comparando o custo total de cada estratégia:

- **Uma única busca em dados desordenados**: busca sequencial custa $\Theta(n)$; ordenar para usar busca binária custaria $\Theta(n \log n) + \Theta(\log n) \in \Theta(n \log n)$, que é pior. Use busca sequencial.
- **Muitas buscas ($k$ buscas) sobre os mesmos dados**: sequencial custa $k \cdot \Theta(n)$; pré-ordenar e usar binária custa $\Theta(n \log n) + k \cdot \Theta(\log n)$. Para $k$ grande (a partir de $k \in \Omega(\log n)$, aproximadamente), a pré-ordenação compensa. Use busca binária.
- **Dados já ordenados**: busca binária sempre, pois $\Theta(\log n) \ll \Theta(n)$.

### Questão 2

O algoritmo `heapSortPriority` (ordenação usando uma fila de prioridade auxiliar) é *in place* ou *not in place*?

**Resolução:** *Not in place!* O algoritmo cria uma fila de prioridade $Q$ separada e insere nela todos os $n$ elementos do array antes de removê-los em ordem, ou seja, usa $\Theta(n)$ de memória auxiliar.

### Questão 3

Qual é a complexidade do HeapSort no melhor e no pior caso? Ele é *in place* ou *not in place*?

**Resolução:** $\Theta(n \log n)$ no melhor e no pior caso! Isso acontece porque a altura do heap é sempre $\log n$, e realizamos a extração para os $n$ elementos. Ele não tem crise do pior caso como o Quicksort. E é *in place*, pois `buildMaxHeapify`, `Swap` e `maxHeapify` operam todos sobre o próprio array de entrada, sem estrutura auxiliar.

---

## Referências

- LEVITIN, A. **Introduction to The Design and Analysis of Algorithms**. 3ª edição, Pearson, 2012.

*Material elaborado pelo Prof. Matheus Giovanni Pires (PGCC006, UEFS), com agradecimento ao professor João Rocha Jr. pela disponibilização do material original.*
