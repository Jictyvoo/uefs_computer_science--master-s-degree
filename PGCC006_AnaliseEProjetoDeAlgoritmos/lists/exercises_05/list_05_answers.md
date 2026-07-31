# Lista de Exercícios 05 - Respostas

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

> [!info] Padrão de resolução
> Para cada algoritmo seguimos o roteiro:
> **(1)** ideia central e pseudocódigo
> **(2)** trace passo-a-passo sobre um vetor exemplo (uma linha da tabela por passagem/iteração)
> **(3)** contagem das operações básicas
> **(4)** classificação assintótica nos casos melhor, médio e pior.
>
> Para manter os traces comparáveis entre as questões, todos os algoritmos de ordenação usam o **mesmo vetor de entrada**:
> $$ v = [\,45,\; 8,\; 23,\; 12,\; 4,\; 16\,], \qquad n = 6 $$

---

## Questão 01

> [!question] Enunciado
> Explique a diferença entre um algoritmo *in place* e *not in place*. Exemplifique um algoritmo para cada um dos casos.

A diferença está na **memória auxiliar** que o algoritmo consome além da própria entrada.

- Um algoritmo é **in place** quando transforma a entrada usando apenas uma quantidade **constante** de espaço extra, $O(1)$, tipicamente algumas variáveis de índice e uma temporária para trocas. O resultado sobrescreve a estrutura original.
- Um algoritmo é **not in place** quando precisa de estrutura auxiliar cujo tamanho **cresce com a entrada**, em geral $\Theta(n)$, produzindo o resultado em uma área de memória separada.

> [!note] Convenção sobre a pilha de recursão
> Algoritmos recursivos que só usam $O(1)$ por chamada, mas mantêm $O(\log n)$ quadros na pilha - como o QuickSort - costumam ser classificados como *in place* na literatura, já que o consumo não é proporcional a $n$.

**Exemplo *in place* - SelectionSort**: as trocas acontecem dentro do próprio vetor e o único espaço extra é o índice do menor elemento e a variável de troca.

```pseudo
for i ← 0; i < n - 1; i++ do
    smaller ← i;
    for j ← i + 1; j < n; j++ do
        if v[j] < v[smaller] then
            smaller ← j;
        end
    end
    swap(v[i], v[smaller]);
end
```

$$
\text{Espaço auxiliar} = O(1)
$$

**Exemplo *not in place* - MergeSort**: a intercalação não consegue combinar duas metades ordenadas sem um vetor auxiliar do tamanho do trecho que está sendo unido.

```pseudo
Merge(v, left, mid, right):
    aux ← new vector[right - left + 1];
    ...copia os elementos intercalados de v para aux...
    ...copia aux de volta para v[left..right]...
```

$$
\text{Espaço auxiliar} = \Theta(n)
$$

> [!success] Resumo da diferença
> *In place* troca memória por reescrita da entrada ($O(1)$ extra, entrada destruída)&nbsp;•&nbsp;*not in place* gasta $\Theta(n)$ de memória adicional, mas pode preservar a entrada original.

---

## Questão 02

> [!question] Enunciado
> Em quais situações você optaria por desenvolver um algoritmo utilizando a estratégia Força Bruta?

Força Bruta resolve o problema aplicando **diretamente a definição do enunciado**, enumerando todas as possibilidades sem explorar estrutura alguma. É a estratégia de escolha quando:

1. **A entrada é pequena ou limitada por natureza.** Se $n$ é sabidamente pequeno, um $\Theta(n^2)$ simples roda em tempo desprezível e não compensa a complexidade de implementação de um algoritmo sofisticado.
2. **O problema é executado raramente.** Uma rotina chamada uma vez por dia não justifica otimização; o custo de desenvolvimento e manutenção supera o ganho de tempo de execução.
3. **Não se conhece algoritmo melhor.** Para muitos problemas (caixeiro-viajante, mochila 0-1, satisfatibilidade) a enumeração exaustiva é a única solução exata conhecida, e o esforço se concentra em podar o espaço de busca.
4. **É preciso de uma referência de corretude.** A versão força bruta é simples o bastante para ser obviamente correta, servindo de **oráculo** para testar uma implementação otimizada sobre entradas aleatórias.
5. **Serve de ponto de partida (*baseline*).** Ela estabelece o limite superior de custo que qualquer melhoria precisa bater, e frequentemente revela a estrutura do problema que leva ao algoritmo eficiente.
6. **A simplicidade é o requisito dominante.** Protótipos, provas de conceito e código que precisa ser lido e auditado com facilidade se beneficiam da solução direta.

> [!check] Quando **não** usar
> Quando $n$ é grande e o crescimento é super-linear&nbsp;
> •&nbsp;quando o algoritmo está em caminho crítico de desempenho&nbsp;
> •&nbsp;quando existe solução conhecida com complexidade estritamente melhor.

---

## Questão 03

> [!question] Enunciado
> Explique passo-a-passo como o algoritmo BubbleSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

O BubbleSort percorre o vetor repetidamente comparando **pares adjacentes** e trocando-os quando estão fora de ordem.
A cada passagem completa, o maior elemento ainda não posicionado "borbulha" até o fim do trecho não ordenado, de modo que, após a passagem $i$, os $i$ últimos elementos já estão em suas posições definitivas.

```pseudo
input : A vector v[0..n - 1]
output: v ordenado de forma ascendente

for i ← 0; i < n - 1; i++ do
    swapped ← false;
    for j ← 0; j < n - 1 - i; j++ do
        if v[j] > v[j + 1] then
            swap(v[j], v[j + 1]);
            swapped ← true;
        end
    end
    if swapped = false then
        break;
    end
end
return v
```

**Passo a passo**

1. Compara $v[j]$ com $v[j+1]$ para $j = 0, 1, \dots, n-2-i$.
2. Se $v[j] > v[j+1]$, troca os dois.
3. Ao fim da passagem, a posição $n-1-i$ está definitivamente ordenada e o limite do laço interno encolhe.
4. Se uma passagem inteira não realizar nenhuma troca, o vetor já está ordenado e o algoritmo para (flag `swapped`).

**Trace com $v = [45, 8, 23, 12, 4, 16]$**

| Passagem | Comparações | Vetor ao final da passagem | Trocas | Fixado |
|:-:|:-:|---|:-:|:-:|
| 1 | $j = 0..4$ | $[8, 23, 12, 4, 16, \mathbf{45}]$ | 5 | $45$ |
| 2 | $j = 0..3$ | $[8, 12, 4, 16, \mathbf{23}, 45]$ | 3 | $23$ |
| 3 | $j = 0..2$ | $[8, 4, 12, \mathbf{16}, 23, 45]$ | 1 | $16$ |
| 4 | $j = 0..1$ | $[4, 8, \mathbf{12}, 16, 23, 45]$ | 1 | $12$ |
| 5 | $j = 0..0$ | $[4, 8, 12, 16, 23, 45]$ | 0 | - |

Detalhando a **primeira passagem**, que é onde o $45$ atravessa o vetor inteiro:

| $j$ | Comparação | Ação | Vetor |
|:-:|:-:|:-:|---|
| 0 | $45 > 8$ | troca | $[8, 45, 23, 12, 4, 16]$ |
| 1 | $45 > 23$ | troca | $[8, 23, 45, 12, 4, 16]$ |
| 2 | $45 > 12$ | troca | $[8, 23, 12, 45, 4, 16]$ |
| 3 | $45 > 4$ | troca | $[8, 23, 12, 4, 45, 16]$ |
| 4 | $45 > 16$ | troca | $[8, 23, 12, 4, 16, 45]$ |

Na quinta passagem nenhuma troca ocorre, a flag `swapped` permanece falsa e o algoritmo encerra.

> [!success] Resultado
> $$ [4,\; 8,\; 12,\; 16,\; 23,\; 45] $$
> Total de comparações: $5 + 4 + 3 + 2 + 1 = 15 = \dfrac{n(n-1)}{2}$&nbsp;•&nbsp;total de trocas: $10$.

---

## Questão 04

> [!question] Enunciado
> Explique passo-a-passo como o algoritmo SelectionSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

O SelectionSort divide o vetor em um prefixo **já ordenado** e um sufixo **não ordenado**. A cada iteração ele varre todo o sufixo procurando o **menor** elemento e o troca com a primeira posição do sufixo, aumentando o prefixo ordenado em uma posição.

```pseudo
input : A vector v[0..n - 1]
output: v ordenado de forma ascendente

for i ← 0; i < n - 1; i++ do
    smaller ← i;
    for j ← i + 1; j < n; j++ do
        if v[j] < v[smaller] then
            smaller ← j;
        end
    end
    if smaller ≠ i then
        swap(v[i], v[smaller]);
    end
end
return v
```

**Passo a passo**

1. Assume que o menor do sufixo $v[i..n-1]$ está na posição $i$ (`smaller ← i`).
2. Varre $j = i+1, \dots, n-1$ atualizando `smaller` sempre que encontra algo menor.
3. Troca $v[i]$ com $v[smaller]$, fixando a posição $i$.
4. Repete para $i = 0, 1, \dots, n-2$; a última posição fica correta por eliminação.

**Trace com $v = [45, 8, 23, 12, 4, 16]$**

| $i$ | Sufixo $v[i..n-1]$ | Menor (valor @ índice) | Troca | Vetor ao final |
|:-:|---|:-:|:-:|---|
| 0 | $[45, 8, 23, 12, 4, 16]$ | $4$ @ 4 | $v[0] \leftrightarrow v[4]$ | $[\mathbf{4}, 8, 23, 12, 45, 16]$ |
| 1 | $[8, 23, 12, 45, 16]$ | $8$ @ 1 | nenhuma | $[4, \mathbf{8}, 23, 12, 45, 16]$ |
| 2 | $[23, 12, 45, 16]$ | $12$ @ 3 | $v[2] \leftrightarrow v[3]$ | $[4, 8, \mathbf{12}, 23, 45, 16]$ |
| 3 | $[23, 45, 16]$ | $16$ @ 5 | $v[3] \leftrightarrow v[5]$ | $[4, 8, 12, \mathbf{16}, 45, 23]$ |
| 4 | $[45, 23]$ | $23$ @ 5 | $v[4] \leftrightarrow v[5]$ | $[4, 8, 12, 16, \mathbf{23}, 45]$ |

> [!success] Resultado
> $$ [4,\; 8,\; 12,\; 16,\; 23,\; 45] $$
> Comparações: $5 + 4 + 3 + 2 + 1 = 15 = \dfrac{n(n-1)}{2}$&nbsp;•&nbsp;trocas efetivas: $4$ (no máximo $n-1$).

A diferença prática para o BubbleSort fica visível aqui: o número de **comparações** é idêntico, mas o SelectionSort faz $O(n)$ trocas contra $O(n^2)$ do BubbleSort.

---

## Questão 05

> [!question] Enunciado
> Analise a complexidade do BubbleSort e do SelectionSort para os seguintes casos:
> **a.** vetor com números aleatórios,
> **b.** vetor ordenado de forma ascendente,
> **c.** vetor ordenado de forma descendente.

A operação básica de ambos é a **comparação entre elementos**. O ponto-chave é que o SelectionSort executa os dois laços **incondicionalmente**, enquanto o BubbleSort com a flag `swapped` pode encerrar antes.

**Contagem de comparações**

Nos dois algoritmos, quando todas as passagens são executadas:

$$
C(n) = \sum_{i=0}^{n-2} (n - 1 - i) = (n-1) + (n-2) + \cdots + 1 = \frac{n(n-1)}{2} \in \Theta(n^2)
$$

### a) Vetor com números aleatórios

- **BubbleSort** - em média são necessárias $\Theta(n)$ passagens até não haver mais trocas, cada uma com $\Theta(n)$ comparações. O número esperado de trocas é o número de inversões, $\dfrac{n(n-1)}{4}$ em média.
- **SelectionSort** - a estrutura da entrada é irrelevante: sempre $\dfrac{n(n-1)}{2}$ comparações e no máximo $n-1$ trocas.

$$
\text{BubbleSort} \in \Theta(n^2) \qquad \text{SelectionSort} \in \Theta(n^2)
$$

### b) Vetor ordenado de forma ascendente

- **BubbleSort** - é o **melhor caso**. A primeira passagem faz $n-1$ comparações, não realiza nenhuma troca, a flag `swapped` permanece falsa e o algoritmo encerra.

$$
\text{BubbleSort} \in \Theta(n) \quad \text{(com flag)}, \qquad \Theta(n^2) \quad \text{(sem flag)}
$$

- **SelectionSort** - continua varrendo todo o sufixo em toda iteração, mesmo já ordenado, e nunca troca nada.

$$
\text{SelectionSort} \in \Theta(n^2)
$$

### c) Vetor ordenado de forma descendente

É o **pior caso** de ambos em número de movimentações.

- **BubbleSort** - toda comparação resulta em troca: $\dfrac{n(n-1)}{2}$ comparações e $\dfrac{n(n-1)}{2}$ trocas.
- **SelectionSort** - mesmas $\dfrac{n(n-1)}{2}$ comparações de sempre, com $\left\lfloor n/2 \right\rfloor$ trocas
  (o vetor é revertido em pares).

$$
\text{BubbleSort} \in \Theta(n^2) \qquad \text{SelectionSort} \in \Theta(n^2)
$$

> [!summary] Questão 05
> | Caso | BubbleSort (comparações) | BubbleSort (trocas) | SelectionSort (comparações) | SelectionSort (trocas) |
> |---|:-:|:-:|:-:|:-:|
> | a) aleatório | $\Theta(n^2)$ | $\Theta(n^2)$ | $\Theta(n^2)$ | $\Theta(n)$ |
> | b) ascendente | $\Theta(n)$ | $0$ | $\Theta(n^2)$ | $0$ |
> | c) descendente | $\Theta(n^2)$ | $\dfrac{n(n-1)}{2}$ | $\Theta(n^2)$ | $\left\lfloor n/2 \right\rfloor$ |

---

## Questão 06

> [!question] Enunciado
> Você recebe uma matriz booleana $A[0..n-1, 0..n-1]$, com $n > 3$, que é a matriz de adjacência de um grafo modelando uma rede com topologia **anel**, **estrela** ou **malha totalmente conectada**. Projete um algoritmo de força bruta para determinar qual a topologia da rede.

**Ideia** - as três topologias são **completamente distinguíveis pelo grau dos vértices**, e o grau do vértice $i$ é apenas a soma da linha $i$ da matriz de adjacência:

$$
\deg(i) = \sum_{j=0}^{n-1} A[i][j]
$$

**ring**

```mermaid
graph LR
    R1((1)) --- R2((2))
    R2 --- R3((3))
    R3 --- R4((4))
    R4 --- R5((5))
    R5 --- R6((6))
    R6 --- R1
```

**star**

```mermaid
graph LR
    S1((1)) --- S2((2))
    S1 --- S3((3))
    S1 --- S4((4))
    S1 --- S5((5))
    S1 --- S6((6))
```

**fully connected mesh**

```mermaid
graph LR
    M1((1)) --- M2((2))
    M1 --- M3((3))
    M1 --- M4((4))
    M1 --- M5((5))
    M1 --- M6((6))
    M2 --- M3
    M2 --- M4
    M2 --- M5
    M2 --- M6
    M3 --- M4
    M3 --- M5
    M3 --- M6
    M4 --- M5
    M4 --- M6
    M5 --- M6
```

**Assinaturas de grau**

| Topologia | Sequência de graus | Nº de arestas |
|---|---|:-:|
| anel (*ring*) | todos os $n$ vértices com $\deg = 2$ | $n$ |
| estrela (*star*) | um vértice com $\deg = n-1$ e os outros $n-1$ com $\deg = 1$ | $n - 1$ |
| malha (*mesh*) | todos os $n$ vértices com $\deg = n-1$ | $\dfrac{n(n-1)}{2}$ |

> [!note] Por que $n > 3$ é necessário
> As assinaturas só são mutuamente exclusivas quando $n > 3$. Para $n = 3$ teríamos $n - 1 = 2$, e o anel de três vértices seria idêntico à malha completa $K_3$. A restrição do enunciado garante $n - 1 > 2$, separando anel de malha.

**Algoritmo**

```pseudo
input : A boolean matrix A[0..n-1, 0..n-1], n > 3
output: "ring", "star", "mesh" ou "unknown"

for i ← 0; i < n; i++ do
    deg[i] ← 0;
    for j ← 0; j < n; j++ do
        if A[i][j] = true then
            deg[i] ← deg[i] + 1;
        end
    end
end

allTwo ← true;
allFull ← true;
centers ← 0;
leaves ← 0;
for i ← 0; i < n; i++ do
    if deg[i] ≠ 2 then
        allTwo ← false;
    end
    if deg[i] ≠ n - 1 then
        allFull ← false;
    end
    if deg[i] = n - 1 then
        centers ← centers + 1;
    end
    if deg[i] = 1 then
        leaves ← leaves + 1;
    end
end

if allFull = true then
    return "mesh";
end
if allTwo = true then
    return "ring";
end
if centers = 1 and leaves = n - 1 then
    return "star";
end
return "unknown"
```

**Análise de complexidade** - o cálculo dos graus percorre a matriz inteira, $n^2$ acessos, e a classificação percorre o vetor `deg` uma vez, $n$ acessos:

$$
T(n) = \Theta(n^2) + \Theta(n) = \boxed{\;\Theta(n^2)\;}
$$

> [!check] Limite inferior
> $\Theta(n^2)$ é **ótimo** para esta representação: qualquer algoritmo precisa ler ao menos uma fração constante das $n^2$ posições da matriz para distinguir as topologias.

---

## Questão 07

> [!question] Enunciado
> Considere o problema de contar, em um determinado texto, o número de substrings que começam com um A e terminam com um B. Por exemplo, existem quatro desses substrings em `CABAAXBYA`. Projete um algoritmo de força bruta para esta tarefa.

**Ideia** - aplicar a definição literalmente: para cada par de posições $(i, j)$ com $i < j$, verificar se $s[i] = \texttt{A}$ e $s[j] = \texttt{B}$. Cada par válido corresponde a exatamente uma substring.

```pseudo
input : A string s[0..n - 1]
output: O número de substrings que começam com 'A' e terminam com 'B'

count ← 0;
for i ← 0; i < n - 1; i++ do
    if s[i] = 'A' then
        for j ← i + 1; j < n; j++ do
            if s[j] = 'B' then
                count ← count + 1;
            end
        end
    end
end
return count
```

**Trace com $s = \texttt{CABAAXBYA}$, $n = 9$**

| Índice | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| Caractere | C | **A** | **B** | **A** | **A** | X | **B** | Y | **A** |

Posições de `A`: $\{1, 3, 4, 8\}$&nbsp;•&nbsp;posições de `B`: $\{2, 6\}$.

| $i$ ($s[i] = \texttt{A}$) | `B` em $j > i$ | Substrings encontradas | Parcial |
|:-:|:-:|---|:-:|
| 1 | $j = 2,\, 6$ | `AB`, `ABAAXB` | 2 |
| 3 | $j = 6$ | `AAXB` | 3 |
| 4 | $j = 6$ | `AXB` | 4 |
| 8 | nenhum | - | 4 |

> [!success] Resultado
> $$ count = 4 $$
> Confere com o enunciado: `AB`, `ABAAXB`, `AAXB` e `AXB`.

**Análise de complexidade** - no pior caso (string toda de `A`) o laço interno roda para todo $i$:

$$
C(n) = \sum_{i=0}^{n-2} (n - 1 - i) = \frac{n(n-1)}{2} \in \Theta(n^2)
$$

> [!note]- Melhoria para $\Theta(n)$ - varredura única
> Não é preciso enumerar pares. Basta manter quantos `A` já foram vistos: ao encontrar um `B` na posição $j$, todos os
> `A` anteriores formam uma substring válida terminando em $j$.
> ```pseudo
> count ← 0;
> countA ← 0;
> for i ← 0; i < n; i++ do
>     if s[i] = 'A' then
>         countA ← countA + 1;
>     end
>     if s[i] = 'B' then
>         count ← count + countA;
>     end
> end
> return count
> ```
> No exemplo: em $j = 2$ há $1$ `A` acumulado $\Rightarrow count = 1$; em $j = 6$ há $3$ `A` acumulados
> $\Rightarrow count = 1 + 3 = 4$. $\;\Theta(n)$ tempo e $O(1)$ espaço.

---

## Questão 08

> [!question] Enunciado
> Explique passo-a-passo como o algoritmo Lomuto partition funciona. Ilustre o seu funcionamento a partir de um exemplo.

O particionamento de **Lomuto** reorganiza um trecho $v[lo..hi]$ em torno de um **pivô** - por convenção o último elemento - de modo que ao final tudo à esquerda do pivô seja $\le$ pivô e tudo à direita seja $>$ pivô. Ele devolve a posição definitiva do pivô.

```pseudo
input : A vector v, os índices lo e hi
output: A posição final do pivô

Lomuto(v, lo, hi):
    pivot ← v[hi];
    i ← lo - 1;
    for j ← lo; j < hi; j++ do
        if v[j] ≤ pivot then
            i ← i + 1;
            swap(v[i], v[j]);
        end
    end
    swap(v[i + 1], v[hi]);
    return i + 1
```

**Invariante** - antes de cada iteração do laço, $v[lo..i] \le pivot$ e $v[i+1..j-1] > pivot$. O índice $i$ marca o **fim da zona dos pequenos** e $j$ é o cursor de varredura.

**Passo a passo**

1. Escolhe $pivot = v[hi]$ e inicia $i$ uma posição antes do trecho.
2. Varre $j$ de $lo$ até $hi-1$. Sempre que $v[j] \le pivot$, avança $i$ e troca $v[i]$ com $v[j]$, empurrando o elemento pequeno para o começo.
3. Ao final, troca $v[i+1]$ com o pivô, colocando-o exatamente na fronteira entre as duas zonas.

**Trace com $v = [45, 8, 23, 12, 4, 16]$, $lo = 0$, $hi = 5$, $pivot = 16$**

| $j$ | $v[j]$ | $v[j] \le 16$? | $i$ | Troca | Vetor |
|:-:|:-:|:-:|:-:|:-:|---|
| - | - | - | $-1$ | - | $[45, 8, 23, 12, 4, \mathbf{16}]$ |
| 0 | 45 | não | $-1$ | - | $[45, 8, 23, 12, 4, \mathbf{16}]$ |
| 1 | 8 | sim | 0 | $v[0] \leftrightarrow v[1]$ | $[8, 45, 23, 12, 4, \mathbf{16}]$ |
| 2 | 23 | não | 0 | - | $[8, 45, 23, 12, 4, \mathbf{16}]$ |
| 3 | 12 | sim | 1 | $v[1] \leftrightarrow v[3]$ | $[8, 12, 23, 45, 4, \mathbf{16}]$ |
| 4 | 4 | sim | 2 | $v[2] \leftrightarrow v[4]$ | $[8, 12, 4, 45, 23, \mathbf{16}]$ |
| fim | - | - | 2 | $v[3] \leftrightarrow v[5]$ | $[8, 12, 4, \mathbf{16}, 23, 45]$ |

> [!success] Resultado
> Retorna $i + 1 = 3$. O pivô $16$ está na posição $3$, com
> $$ \underbrace{[8,\,12,\,4]}_{\le\,16} \quad \mathbf{16} \quad \underbrace{[23,\,45]}_{>\,16} $$

**Análise de complexidade** - o laço executa exatamente $hi - lo$ iterações, uma comparação por iteração:

$$
T(n) = \Theta(n), \qquad \text{espaço auxiliar } O(1)
$$

> [!warning] Lomuto não é estável
> As trocas movem elementos por cima de outros iguais, então a ordem relativa de chaves iguais não é preservada. Além disso, o desempenho degrada em vetores com muitos elementos repetidos, pois todos caem na mesma partição.

---

## Questão 09

> [!question] Enunciado
> Explique passo-a-passo como o algoritmo QuickSelect funciona. Ilustre o seu funcionamento a partir de um exemplo.

O **QuickSelect** encontra o $k$-ésimo menor elemento sem ordenar o vetor inteiro. Ele usa o mesmo particionamento do QuickSort, mas **recursa em apenas um dos lados**: depois de particionar, a posição do pivô já é a posição definitiva dele no vetor ordenado, então basta comparar essa posição com $k$ e descartar metade do trabalho.

```pseudo
input : A vector v, os índices lo e hi, e o índice k (0-based)
output: O k-ésimo menor elemento de v

QuickSelect(v, lo, hi, k):
    if lo = hi then
        return v[lo];
    end
    p ← Lomuto(v, lo, hi);
    if p = k then
        return v[p];
    else if k < p then
        return QuickSelect(v, lo, p - 1, k);
    else
        return QuickSelect(v, p + 1, hi, k);
    end
```

**Passo a passo**

1. Particiona o trecho corrente e obtém a posição final $p$ do pivô.
2. Se $p = k$, o pivô **é** o elemento procurado - retorna.
3. Se $k < p$, o alvo está à esquerda; repete apenas em $v[lo..p-1]$.
4. Caso contrário, repete apenas em $v[p+1..hi]$.

**Trace com $v = [45, 8, 23, 12, 4, 16]$, procurando o 3º menor ($k = 2$ em base 0)**

| Chamada | Trecho | Pivô | Vetor após partição | $p$ | Decisão |
|:-:|---|:-:|---|:-:|---|
| 1 | $v[0..5]$ | $16$ | $[8, 12, 4, \mathbf{16}, 23, 45]$ | 3 | $k = 2 < 3$ → esquerda $v[0..2]$ |
| 2 | $v[0..2]$ | $4$ | $[\mathbf{4}, 12, 8, 16, 23, 45]$ | 0 | $k = 2 > 0$ → direita $v[1..2]$ |
| 3 | $v[1..2]$ | $8$ | $[4, \mathbf{8}, 12, 16, 23, 45]$ | 1 | $k = 2 > 1$ → direita $v[2..2]$ |
| 4 | $v[2..2]$ | - | $[4, 8, \mathbf{12}, 16, 23, 45]$ | - | $lo = hi$ → retorna $v[2]$ |

> [!success] Resultado
> $$ \text{3º menor} = 12 $$
> Conferindo com o vetor ordenado $[4, 8, \mathbf{12}, 16, 23, 45]$, a posição $2$ contém de fato o $12$.

**Análise de complexidade**

- **Caso médio** - a cada nível o trecho é reduzido a uma fração constante (em média à metade), então o custo é uma série geométrica:

$$
T(n) = T(n/2) + \Theta(n) \;\Longrightarrow\; T(n) = \Theta(n) + \Theta(n/2) + \Theta(n/4) + \cdots = \Theta(n)
$$

- **Pior caso** - se o pivô é sempre o extremo, o trecho encolhe de apenas uma posição por chamada:

$$
T(n) = T(n-1) + \Theta(n) \;\Longrightarrow\; T(n) = \Theta(n^2)
$$

> [!check] Linear em média&nbsp;•&nbsp;$\Theta(n^2)$ no pior caso&nbsp;•&nbsp;o algoritmo *median of medians* garante
> $\Theta(n)$ também no pior caso, ao custo de uma constante muito maior.

---

## Questão 10

> [!question] Enunciado
> Explique passo-a-passo como o algoritmo MergeSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

O MergeSort aplica **divisão e conquista** em três etapas: **dividir** o vetor ao meio, **conquistar** ordenando recursivamente cada metade e **combinar** as duas metades ordenadas em um único vetor ordenado (a intercalação, ou *merge*).

```pseudo
input : A vector v, os índices left e right
output: v[left..right] ordenado

MergeSort(v, left, right):
    if left < right then
        mid ← (left + right) / 2;
        MergeSort(v, left, mid);
        MergeSort(v, mid + 1, right);
        Merge(v, left, mid, right);
    end
```

```pseudo
Merge(v, left, mid, right):
    aux ← new vector[right - left + 1];
    i ← left;
    j ← mid + 1;
    k ← 0;
    while i ≤ mid and j ≤ right do
        if v[i] ≤ v[j] then
            aux[k] ← v[i];
            i ← i + 1;
        else
            aux[k] ← v[j];
            j ← j + 1;
        end
        k ← k + 1;
    end
    while i ≤ mid do
        aux[k] ← v[i]; i ← i + 1; k ← k + 1;
    end
    while j ≤ right do
        aux[k] ← v[j]; j ← j + 1; k ← k + 1;
    end
    copia aux[0..k-1] para v[left..right];
```

**Trace com $v = [45, 8, 23, 12, 4, 16]$ - fase de divisão**

```text
                  [45, 8, 23, 12, 4, 16]
                 /                      \
        [45, 8, 23]                  [12, 4, 16]
        /        \                   /         \
     [45]      [8, 23]            [12]       [4, 16]
                /    \                        /    \
             [8]    [23]                    [4]    [16]
```

**Fase de combinação (*merge*)**

| Passo | Metade esquerda | Metade direita | Resultado intercalado |
|:-:|---|---|---|
| 1 | $[8]$ | $[23]$ | $[8, 23]$ |
| 2 | $[45]$ | $[8, 23]$ | $[8, 23, 45]$ |
| 3 | $[4]$ | $[16]$ | $[4, 16]$ |
| 4 | $[12]$ | $[4, 16]$ | $[4, 12, 16]$ |
| 5 | $[8, 23, 45]$ | $[4, 12, 16]$ | $[4, 8, 12, 16, 23, 45]$ |

Detalhando a **intercalação final** (passo 5), com $L = [8, 23, 45]$ e $R = [4, 12, 16]$:

| Comparação | Menor escolhido | `aux` |
|:-:|:-:|---|
| $8$ vs $4$ | $4$ (de $R$) | $[4]$ |
| $8$ vs $12$ | $8$ (de $L$) | $[4, 8]$ |
| $23$ vs $12$ | $12$ (de $R$) | $[4, 8, 12]$ |
| $23$ vs $16$ | $16$ (de $R$) | $[4, 8, 12, 16]$ |
| $R$ esgotado | copia resto de $L$ | $[4, 8, 12, 16, 23, 45]$ |

> [!success] Resultado
> $$ [4,\; 8,\; 12,\; 16,\; 23,\; 45] $$

**Análise de complexidade** - a recorrência é a mesma em qualquer entrada, já que a divisão é sempre pela metade e a intercalação sempre percorre os $n$ elementos:

$$
T(n) = 2\,T\!\left(\frac{n}{2}\right) + \Theta(n)
$$

Pelo Teorema Mestre, $a = 2$, $b = 2$, $f(n) = \Theta(n)$ e $n^{\log_b a} = n^{\log_2 2} = n$, portanto **Caso 2**:

$$
\boxed{\;T(n) = \Theta(n \log n)\;}
$$

O espaço auxiliar é $\Theta(n)$ - o MergeSort é *not in place*, como visto na Questão 01. Em compensação, ele é **estável** (a condição $v[i] \le v[j]$ prioriza a metade esquerda em caso de empate).

---

## Questão 11

> [!question] Enunciado
> Explique passo-a-passo como o algoritmo QuickSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

O QuickSort também é **divisão e conquista**, mas o trabalho pesado está na **divisão**, não na combinação: ele particiona o vetor em torno de um pivô (Questão 08), colocando-o na posição definitiva, e então ordena recursivamente os dois lados. Não há etapa de combinação - quando as recursões terminam, o vetor já está ordenado.

```pseudo
input : A vector v, os índices lo e hi
output: v[lo..hi] ordenado

QuickSort(v, lo, hi):
    if lo < hi then
        p ← Lomuto(v, lo, hi);
        QuickSort(v, lo, p - 1);
        QuickSort(v, p + 1, hi);
    end
```

**Trace com $v = [45, 8, 23, 12, 4, 16]$** (pivô = último elemento do trecho)

| Chamada | Trecho | Pivô | Vetor após partição | $p$ | Subproblemas |
|:-:|---|:-:|---|:-:|---|
| 1 | $v[0..5]$ | $16$ | $[8, 12, 4, \mathbf{16}, 23, 45]$ | 3 | $v[0..2]$ e $v[4..5]$ |
| 2 | $v[0..2]$ | $4$ | $[\mathbf{4}, 12, 8, 16, 23, 45]$ | 0 | $\varnothing$ e $v[1..2]$ |
| 3 | $v[1..2]$ | $8$ | $[4, \mathbf{8}, 12, 16, 23, 45]$ | 1 | $\varnothing$ e $v[2..2]$ |
| 4 | $v[4..5]$ | $45$ | $[4, 8, 12, 16, 23, \mathbf{45}]$ | 5 | $v[4..4]$ e $\varnothing$ |

Trechos com $lo \ge hi$ são casos base e retornam imediatamente.

> [!success] Resultado
> $$ [4,\; 8,\; 12,\; 16,\; 23,\; 45] $$

**Análise de complexidade** - depende inteiramente do **balanceamento das partições**.

- **Melhor caso / caso médio** - o pivô divide o trecho em duas metades comparáveis:

$$
T(n) = 2\,T\!\left(\frac{n}{2}\right) + \Theta(n) \;\Longrightarrow\; T(n) = \Theta(n \log n)
$$

- **Pior caso** - o pivô é sempre o menor ou o maior elemento e uma das partições fica vazia:

$$
T(n) = T(n-1) + \Theta(n) \;\Longrightarrow\; T(n) = \Theta(n^2)
$$

O espaço auxiliar é $O(\log n)$ no caso médio (pilha de recursão) e $O(n)$ no pior caso; o QuickSort é considerado *in place* e **não é estável**.

---

## Questão 12

> [!question] Enunciado
> Analise a complexidade do MergeSort e do QuickSort para os seguintes casos:
> **a.** vetor com números aleatórios,
> **b.** vetor ordenado de forma ascendente,
> **c.** vetor ordenado de forma descendente.

A distinção fundamental: o **MergeSort é indiferente à entrada** (a divisão é sempre pelo índice do meio), enquanto o **QuickSort depende do pivô**. A análise abaixo assume a partição de Lomuto com **pivô no último elemento**.

### a) Vetor com números aleatórios

- **MergeSort** - $T(n) = 2T(n/2) + \Theta(n) \Rightarrow \Theta(n \log n)$.
- **QuickSort** - o pivô aleatório divide o vetor em proporções razoáveis com alta probabilidade. Mesmo uma divisão péssima porém constante, como $1{:}9$, mantém a altura logarítmica:

$$
T(n) = T\!\left(\frac{n}{10}\right) + T\!\left(\frac{9n}{10}\right) + \Theta(n) \in \Theta(n \log n)
$$

$$
\text{MergeSort} \in \Theta(n \log n) \qquad \text{QuickSort} \in \Theta(n \log n)
$$

### b) Vetor ordenado de forma ascendente

- **MergeSort** - inalterado, $\Theta(n \log n)$. Ainda faz todas as divisões e intercalações.
- **QuickSort** - **pior caso**. O pivô (último elemento) é sempre o **maior** do trecho, então a partição da direita fica vazia e a da esquerda tem $n-1$ elementos:

$$
T(n) = T(n-1) + \Theta(n) = \sum_{i=1}^{n} \Theta(i) \in \Theta(n^2)
$$

### c) Vetor ordenado de forma descendente

- **MergeSort** - inalterado, $\Theta(n \log n)$.
- **QuickSort** - também **pior caso**. O pivô é sempre o **menor** do trecho, a partição da esquerda fica vazia e a da direita tem $n-1$ elementos, levando à mesma recorrência $T(n) = T(n-1) + \Theta(n) \in \Theta(n^2)$.

> [!warning] O paradoxo do QuickSort
> A entrada já ordenada - intuitivamente a "mais fácil" - é justamente o **pior caso** do QuickSort com pivô fixo nas extremidades. As correções usuais são escolher o pivô **aleatoriamente** ou usar a **mediana de três** ($v[lo]$, $v[mid]$, $v[hi]$), que tornam o pior caso improvável e devolvem $\Theta(n \log n)$ na prática.

> [!summary] Questão 12
> | Caso | MergeSort | QuickSort (pivô = último) | QuickSort (pivô aleatório) |
> |---|:-:|:-:|:-:|
> | a) aleatório | $\Theta(n \log n)$ | $\Theta(n \log n)$ | $\Theta(n \log n)$ |
> | b) ascendente | $\Theta(n \log n)$ | $\Theta(n^2)$ | $\Theta(n \log n)$ |
> | c) descendente | $\Theta(n \log n)$ | $\Theta(n^2)$ | $\Theta(n \log n)$ |

---

## Questão 13

> [!question] Enunciado
> Explique o que é uma heap. Dê um exemplo.

Uma **heap** é uma árvore binária **completa** (todos os níveis preenchidos, exceto possivelmente o último, que é preenchido da esquerda para a direita) que satisfaz a **propriedade de heap**:

- **max-heap** - o valor de todo nó é $\ge$ ao valor de seus filhos, logo o **maior** elemento está na raiz;
- **min-heap** - o valor de todo nó é $\le$ ao valor de seus filhos, logo o **menor** elemento está na raiz.

> [!note] A propriedade é local, não é ordenação total
> A heap **não** é uma estrutura ordenada: ela só garante a relação entre pai e filhos. Nada se pode afirmar sobre a
> ordem relativa entre irmãos ou entre nós de subárvores diferentes.

Por ser uma árvore completa, a heap é representada de forma **implícita em um vetor**, sem ponteiros. Para um nó no índice $i$ (base 0):

$$
\text{pai}(i) = \left\lfloor \frac{i-1}{2} \right\rfloor, \qquad
\text{esq}(i) = 2i + 1, \qquad
\text{dir}(i) = 2i + 2
$$

Como a árvore é completa, a altura é $\left\lfloor \log_2 n \right\rfloor \in \Theta(\log n)$, o que dá o custo das
operações de inserção e remoção.

**Exemplo** - a max-heap construída a partir de $v = [45, 8, 23, 12, 4, 16]$ (a construção é detalhada na Questão 14):

```mermaid
graph TD
    A["45 (i=0)"] --- B["12 (i=1)"]
    A --- C["23 (i=2)"]
    B --- D["8 (i=3)"]
    B --- E["4 (i=4)"]
    C --- F["16 (i=5)"]
```

Como vetor:

| Índice | 0 | 1 | 2 | 3 | 4 | 5 |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| Valor | 45 | 12 | 23 | 8 | 4 | 16 |

**Verificação da propriedade de max-heap**

| Nó | Valor | Filhos | Propriedade |
|:-:|:-:|:-:|:-:|
| $i = 0$ | 45 | 12, 23 | $45 \ge 12$ e $45 \ge 23$ $\checkmark$ |
| $i = 1$ | 12 | 8, 4 | $12 \ge 8$ e $12 \ge 4$ $\checkmark$ |
| $i = 2$ | 23 | 16 | $23 \ge 16$ $\checkmark$ |

> [!success] Aplicações
> Fila de prioridades (inserção e remoção do máximo em $\Theta(\log n)$)&nbsp;•&nbsp;HeapSort&nbsp;•&nbsp;seleção dos
> $k$ maiores elementos&nbsp;•&nbsp;algoritmo de Dijkstra.

---

## Questão 14

> [!question] Enunciado
> Explique passo-a-passo como o algoritmo HeapSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

O HeapSort tem **duas fases**: primeiro transforma o vetor em uma max-heap (*build heap*); depois, repetidamente, troca a raiz - que é o maior elemento - com o último elemento da heap, reduz o tamanho da heap em um e restaura a propriedade de heap com um *sift-down*. Cada troca fixa um elemento em sua posição definitiva, do fim para o começo.

```pseudo
input : A vector v[0..n - 1]
output: v ordenado de forma ascendente

HeapSort(v, n):
    for i ← n/2 - 1; i ≥ 0; i-- do        // fase 1: constrói a max-heap
        SiftDown(v, i, n);
    end
    for size ← n - 1; size > 0; size-- do  // fase 2: extrai o máximo
        swap(v[0], v[size]);
        SiftDown(v, 0, size);
    end
```

```pseudo
SiftDown(v, i, size):
    while true do
        largest ← i;
        left ← 2 * i + 1;
        right ← 2 * i + 2;
        if left < size and v[left] > v[largest] then
            largest ← left;
        end
        if right < size and v[right] > v[largest] then
            largest ← right;
        end
        if largest = i then
            break;
        end
        swap(v[i], v[largest]);
        i ← largest;
    end
```

### Fase 1 - construção da max-heap

Parte-se do último nó **interno**, $i = \lfloor n/2 \rfloor - 1 = 2$, e caminha-se até a raiz.

| $i$ | Nó | Filhos | Maior | Ação | Vetor |
|:-:|:-:|:-:|:-:|:-:|---|
| 2 | 23 | 16 | 23 | nenhuma | $[45, 8, 23, 12, 4, 16]$ |
| 1 | 8 | 12, 4 | 12 | $v[1] \leftrightarrow v[3]$ | $[45, \mathbf{12}, 23, \mathbf{8}, 4, 16]$ |
| 0 | 45 | 12, 23 | 45 | nenhuma | $[45, 12, 23, 8, 4, 16]$ |

> [!success] Max-heap construída
> $$ [45,\; 12,\; 23,\; 8,\; 4,\; 16] $$

### Fase 2 - extrações sucessivas

| Passo | Troca | Vetor após a troca | Heap após *sift-down* | Ordenado |
|:-:|:-:|---|---|---|
| 1 | $v[0] \leftrightarrow v[5]$ | $[16, 12, 23, 8, 4 \mid 45]$ | $[23, 12, 16, 8, 4]$ | $[45]$ |
| 2 | $v[0] \leftrightarrow v[4]$ | $[4, 12, 16, 8 \mid 23, 45]$ | $[16, 12, 4, 8]$ | $[23, 45]$ |
| 3 | $v[0] \leftrightarrow v[3]$ | $[8, 12, 4 \mid 16, 23, 45]$ | $[12, 8, 4]$ | $[16, 23, 45]$ |
| 4 | $v[0] \leftrightarrow v[2]$ | $[4, 8 \mid 12, 16, 23, 45]$ | $[8, 4]$ | $[12, 16, 23, 45]$ |
| 5 | $v[0] \leftrightarrow v[1]$ | $[4 \mid 8, 12, 16, 23, 45]$ | $[4]$ | $[8, 12, 16, 23, 45]$ |

A barra $\mid$ separa a heap ativa (à esquerda) do sufixo já ordenado (à direita).

> [!success] Resultado
> $$ [4,\; 8,\; 12,\; 16,\; 23,\; 45] $$

**Análise de complexidade**

- **Fase 1** - um *sift-down* custa $O(h)$, onde $h$ é a altura do nó. Somando sobre todos os níveis, os nós baratos
  (folhas) são maioria e a soma converge:

$$
\sum_{h=0}^{\lfloor \log_2 n \rfloor} \frac{n}{2^{h+1}} \cdot O(h) = O(n) \sum_{h=0}^{\infty} \frac{h}{2^h} = O(2n) = \Theta(n)
$$

- **Fase 2** - são $n-1$ extrações, cada uma com um *sift-down* de custo $O(\log n)$: $\Theta(n \log n)$.

$$
T(n) = \Theta(n) + \Theta(n \log n) = \boxed{\;\Theta(n \log n)\;}
$$

O espaço auxiliar é $O(1)$ - o HeapSort é *in place* - e o algoritmo **não é estável**.

---

## Questão 15

> [!question] Enunciado
> Analise a complexidade do HeapSort para os seguintes casos: **a.** vetor com números aleatórios, **b.** vetor ordenado de forma ascendente, **c.** vetor ordenado de forma descendente.

O HeapSort é o mais **previsível** dos três algoritmos $\Theta(n \log n)$: a fase 2 sempre executa $n-1$ extrações, e cada extração leva a raiz até uma folha, percorrendo a altura completa $\lfloor \log_2 n \rfloor$ da heap. A ordem inicial só afeta as **constantes** da fase 1.

### a) Vetor com números aleatórios

Construção em $\Theta(n)$ e $n-1$ extrações de $\Theta(\log n)$:

$$
T(n) = \Theta(n) + \Theta(n\log n) = \Theta(n \log n)
$$

### b) Vetor ordenado de forma ascendente

É o caso com **mais trabalho na fase 1**: um vetor ascendente é o oposto de uma max-heap, pois o maior elemento está na última posição e precisa subir até a raiz. Ainda assim, a construção é $\Theta(n)$ e a fase 2 permanece $\Theta(n \log n)$:

$$
T(n) = \Theta(n \log n)
$$

### c) Vetor ordenado de forma descendente

É o caso com **menos trabalho na fase 1**: um vetor descendente **já é** uma max-heap válida (todo pai é $\ge$ que seus filhos), então nenhum *sift-down* realiza troca alguma e a construção custa apenas as $\Theta(n)$ comparações de verificação. A fase 2, porém, não muda:

$$
T(n) = \Theta(n) + \Theta(n\log n) = \Theta(n \log n)
$$

> [!check] O HeapSort é $\Theta(n \log n)$ nos três casos - melhor, médio e pior coincidem. É o preço de nunca ter um
> caso ruim: ele também nunca tem um caso excepcionalmente bom, ao contrário do BubbleSort com vetor já ordenado.

> [!summary] Questão 15
> | Caso | Fase 1 (build) | Fase 2 (extrações) | Total |
> |---|:-:|:-:|:-:|
> | a) aleatório | $\Theta(n)$ | $\Theta(n \log n)$ | $\Theta(n \log n)$ |
> | b) ascendente | $\Theta(n)$, máximo de trocas | $\Theta(n \log n)$ | $\Theta(n \log n)$ |
> | c) descendente | $\Theta(n)$, zero trocas | $\Theta(n \log n)$ | $\Theta(n \log n)$ |

---

## Questão 16

> [!question] Enunciado
> Considere o problema de encontrar a distância entre os dois números mais próximos em um vetor de $n$ números, onde a distância entre $x$ e $y$ é $|x - y|$.
> **a.** Projete um algoritmo de força bruta.
> **b.** Projete um algoritmo baseado em pré-ordenação.
> **c.** Compare a eficiência dos algoritmos.

### a) Força bruta

Aplica-se a definição diretamente: calcula-se $|v[i] - v[j]|$ para **todos** os pares $i < j$ e guarda-se o menor valor.

```pseudo
input : A vector v[0..n - 1], com n ≥ 2
output: A menor distância entre dois elementos de v

minDist ← ∞;
for i ← 0; i < n - 1; i++ do
    for j ← i + 1; j < n; j++ do
        if |v[i] - v[j]| < minDist then
            minDist ← |v[i] - v[j]|;
        end
    end
end
return minDist
```

O número de pares examinados é exatamente:

$$
C(n) = \sum_{i=0}^{n-2} (n - 1 - i) = \binom{n}{2} = \frac{n(n-1)}{2} \in \Theta(n^2)
$$

$$
T_{\text{bruta}}(n) = \Theta(n^2), \qquad \text{espaço } O(1)
$$

### b) Pré-ordenação

**Observação-chave** - em um vetor **ordenado**, os dois números mais próximos são necessariamente **adjacentes**. De fato, se $x < z < y$ no vetor ordenado, então $|x - y| = |x - z| + |z - y| \ge |x - z|$, ou seja, um par não adjacente nunca é estritamente melhor que os pares adjacentes que ele contém. Basta então ordenar e examinar os $n-1$ pares consecutivos.

```pseudo
input : A vector v[0..n - 1], com n ≥ 2
output: A menor distância entre dois elementos de v

Sort(v);                      // MergeSort ou HeapSort: Θ(n log n)
minDist ← ∞;
for i ← 0; i < n - 1; i++ do
    if v[i + 1] - v[i] < minDist then
        minDist ← v[i + 1] - v[i];
    end
end
return minDist
```

$$
T_{\text{pré-ord}}(n) = \underbrace{\Theta(n \log n)}_{\text{ordenação}} + \underbrace{\Theta(n)}_{\text{varredura}} = \Theta(n \log n)
$$

**Trace com $v = [45, 8, 23, 12, 4, 16]$**

Vetor ordenado: $[4, 8, 12, 16, 23, 45]$.

| $i$ | Par adjacente | Distância | $minDist$ |
|:-:|:-:|:-:|:-:|
| 0 | $(4, 8)$ | 4 | 4 |
| 1 | $(8, 12)$ | 4 | 4 |
| 2 | $(12, 16)$ | 4 | 4 |
| 3 | $(16, 23)$ | 7 | 4 |
| 4 | $(23, 45)$ | 22 | 4 |

> [!success] Resultado
> $$ minDist = 4 $$
> Atingido por três pares: $(4, 8)$, $(8, 12)$ e $(12, 16)$. A força bruta examinaria os $\binom{6}{2} = 15$ pares para chegar ao mesmo valor.

### c) Comparação de eficiência

| Critério | Força bruta | Pré-ordenação |
|---|:-:|:-:|
| Tempo | $\Theta(n^2)$ | $\Theta(n \log n)$ |
| Operações no exemplo ($n = 6$) | 15 comparações de pares | ordenação + 5 comparações |
| Espaço auxiliar | $O(1)$ | $O(1)$ com HeapSort, $\Theta(n)$ com MergeSort |
| Preserva a entrada | sim | não (a ordenação reorganiza $v$) |
| Simplicidade | máxima | requer a observação de adjacência |

A pré-ordenação é **assintoticamente superior**: a razão entre os custos é

$$
\frac{n^2}{n \log n} = \frac{n}{\log n} \xrightarrow[n \to \infty]{} \infty
$$

Para $n = 1000$, por exemplo, a força bruta faz cerca de $5 \times 10^5$ comparações de pares contra cerca de $10^4$ operações da ordenação - uma diferença de aproximadamente $50\times$.

> [!check] Para $n$ pequeno a força bruta pode ser mais rápida na prática, pois evita a constante da
> ordenação&nbsp;•&nbsp;a partir de algumas dezenas de elementos a pré-ordenação domina&nbsp;•&nbsp;este é o padrão clássico de **pré-processamento**: gastar $\Theta(n \log n)$ uma vez para tornar a consulta trivial.

---

> [!summary] Resumo - algoritmos de ordenação e seleção
> | Algoritmo | Melhor caso | Caso médio | Pior caso | Espaço auxiliar | Estável? | *In place*? |
> |---|:-:|:-:|:-:|:-:|:-:|:-:|
> | BubbleSort (com flag) | $\Theta(n)$ | $\Theta(n^2)$ | $\Theta(n^2)$ | $O(1)$ | sim | sim |
> | SelectionSort | $\Theta(n^2)$ | $\Theta(n^2)$ | $\Theta(n^2)$ | $O(1)$ | não | sim |
> | MergeSort | $\Theta(n\log n)$ | $\Theta(n\log n)$ | $\Theta(n\log n)$ | $\Theta(n)$ | sim | não |
> | QuickSort (Lomuto) | $\Theta(n\log n)$ | $\Theta(n\log n)$ | $\Theta(n^2)$ | $O(\log n)$ | não | sim |
> | HeapSort | $\Theta(n\log n)$ | $\Theta(n\log n)$ | $\Theta(n\log n)$ | $O(1)$ | não | sim |
> | QuickSelect | $\Theta(n)$ | $\Theta(n)$ | $\Theta(n^2)$ | $O(\log n)$ | - | sim |
