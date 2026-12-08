# Segunda Avaliação - Respostas

**PGCC006 - Análise e Projeto de Algoritmos (2026)**  
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

## Questão 01 (2,5)

> [!question] Enunciado
> Projete um algoritmo de força bruta para calcular o valor de um polinômio $p(x)=a_nx^n+a_{n-1}x^{n-1}+\cdots+a_1x+a_0$. Os parâmetros de entrada são $L[0..n]$, a lista dos coeficientes, e $x$, o ponto de avaliação. O algoritmo deve retornar o valor do polinômio no ponto $x$.

Os coeficientes estão armazenados em ordem crescente de expoente: `L[i]` é o coeficiente de $x^i$.

```python
def calculatePoly(x: int, L: list[int]) -> int:
    # Entrada: x é o ponto de avaliação; L[i] é o coeficiente de x^i.
    # Saída: valor do polinômio definido pelos coeficientes de L em x.
    result = 0
    for i in range(len(L)):
        result = result + L[i] * x**i
    return result
```

O algoritmo calcula cada termo $L[i]x^i$ e soma os termos. O espaço adicional é $O(1)$.

## Questão 02 (2,5)

> [!question] Enunciado
> Projete um algoritmo de diminuir pela metade (diminuir e conquistar) para calcular $\lfloor\log_2 x\rfloor$. Dica: utilize recursividade.

Para inteiro positivo $x$, a divisão inteira por dois descarta o bit menos significativo. Cada chamada recursiva reduz o problema pela metade até atingir o caso-base.

```python
def log2(x: int) -> int:
    # Entrada: inteiro x ≥ 1.
    # Saída: floor(log2(x)).
    if x <= 1:
        return 0
    return 1 + log2(x // 2)
```

Por exemplo, para $x=13$: $1+\text{log2}(6)=2+\text{log2}(3)=3+\text{log2}(1)=3$. A recorrência do tempo é $T(x)=T(\lfloor x/2\rfloor)+\Theta(1)$, portanto o tempo e a profundidade da pilha são $\Theta(\log x)$.

## Questão 03 (2,5)

> [!question] Enunciado
> Explique detalhadamente o funcionamento do algoritmo **Lomuto Partition**. Exemplifique com a entrada `[5, 9, 2, 13, 4]`.

Na partição de Lomuto, escolhe-se o último elemento como pivô. Mantém-se um índice `i` para a fronteira dos elementos menores ou iguais ao pivô; o índice `j` percorre os demais elementos. Quando `A[j]` é menor ou igual ao pivô, `i` avança e os elementos nas posições `i` e `j` são trocados. Ao final, o pivô é colocado entre os elementos menores ou iguais e os maiores.

```python
def lomuto_partition(A: list[int], left: int, right: int) -> int:
    # Entrada: lista A e limites inclusivos left e right.
    # Saída: índice final do pivô, que inicialmente está em A[right].
    pivot = A[right]
    i = left - 1

    for j in range(left, right):
        if A[j] <= pivot:
            i += 1
            A[i], A[j] = A[j], A[i]

    A[i + 1], A[right] = A[right], A[i + 1]
    return i + 1


values = [5, 9, 2, 13, 4]
pivot_index = lomuto_partition(values, 0, len(values) - 1)
```

Para `[5, 9, 2, 13, 4]`, o pivô é `4`. A varredura encontra `2` e o troca para a primeira posição. Ao final, o pivô troca com `5`:

```mermaid
flowchart TD
    S["Início: pivô = 4<br/>i = -1; j = 0<br/>A = [5, 9, 2, 13, 4]"]
    C0{"j = 0: A[j] = 5 ≤ 4?"}
    R0["Não (ramo da entrada)<br/>i = -1; próximo j = 1<br/>A = [5, 9, 2, 13, 4]"]
    X0["Sim (ramo não tomado)<br/>i passaria a 0; troca A[0] com A[0]"]
    C1{"j = 1: A[j] = 9 ≤ 4?"}
    R1["Não (ramo da entrada)<br/>i = -1; próximo j = 2<br/>A = [5, 9, 2, 13, 4]"]
    X1["Sim (ramo não tomado)<br/>i avançaria; ocorreria uma troca"]
    C2{"j = 2: A[j] = 2 ≤ 4?"}
    R2["Sim (ramo da entrada)<br/>i passa de -1 para 0<br/>troca A[0] com A[2]<br/>A = [2, 9, 5, 13, 4]; próximo j = 3"]
    X2["Não (ramo não tomado)<br/>i permaneceria -1; sem troca"]
    C3{"j = 3: A[j] = 13 ≤ 4?"}
    R3["Não (ramo da entrada)<br/>i = 0; j avança para 4; fim da varredura<br/>A = [2, 9, 5, 13, 4]"]
    X3["Sim (ramo não tomado)<br/>i avançaria; ocorreria uma troca"]
    F["Troca final: A[i+1] com A[4]<br/>troca A[1] com A[4]<br/>A = [2, 4, 5, 13, 9]<br/>posição do pivô = 1"]

    S --> C0
    C0 -- Não --> R0 --> C1
    C0 -- Sim --> X0
    C1 -- Não --> R1 --> C2
    C1 -- Sim --> X1
    C2 -- Sim --> R2 --> C3
    C2 -- Não --> X2
    C3 -- Não --> R3 --> F
    C3 -- Sim --> X3
```

```python
print(values)      # [2, 4, 5, 13, 9]
print(pivot_index) # 1
```

O pivô termina no índice `1`; os elementos à esquerda são menores ou iguais a `4`, e os da direita são maiores. A partição executa em $\Theta(n)$ tempo e usa $\Theta(1)$ espaço adicional.

## Questão 04 (2,5)

> [!question] Enunciado
> Explique detalhadamente a complexidade do QuickSort no pior caso. Demonstre o funcionamento do algoritmo para um exemplo.

O pior caso do QuickSort ocorre quando cada pivô produz uma partição de tamanhos $0$ e $n-1$, por exemplo quando a entrada já está ordenada e o algoritmo escolhe sempre o último elemento como pivô. A recorrência é

$$
T(n)=T(n-1)+\Theta(n),\qquad T(1)=\Theta(1).
$$

Somando os custos das partições:

$$
T(n)=\Theta(n)+\Theta(n-1)+\cdots+\Theta(1)=\Theta(n^2).
$$

Exemplo com `[1, 2, 3, 4]` e pivô final: o pivô `4` deixa `[1,2,3]` e `[]`; depois o pivô `3` deixa `[1,2]` e `[]`; em seguida, `2` deixa `[1]` e `[]`. A árvore de recursão fica desbalanceada e tem profundidade $\Theta(n)$. O espaço da pilha recursiva também pode chegar a $\Theta(n)$ no pior caso.

A implementação abaixo reutiliza `lomuto_partition`, definida na questão anterior.

```python
def quicksort(A: list[int], left: int, right: int) -> None:
    # Entrada: lista A e limites inclusivos left e right.
    # Saída: ordena A[left..right] no próprio lugar.
    if left < right:
        pivot_index = lomuto_partition(A, left, right)
        quicksort(A, left, pivot_index - 1)
        quicksort(A, pivot_index + 1, right)


values = [1, 2, 3, 4]
quicksort(values, 0, len(values) - 1)
print(values)  # [1, 2, 3, 4]
```
