# Lista de Exercícios 01 - Respostas

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

> [!info] Padrão de resolução
> Contamos quantas vezes o corpo dos laços executa em função de $n$ (e $m$). Laços que **multiplicam** o
> índice ($i \leftarrow i \cdot 2$) crescem em passos logarítmicos; laços que **incrementam** ($i\texttt{++}$) crescem
> linearmente. A complexidade final é o termo dominante.

---

## Questão 01

> [!question] Enunciado
> Qual o grau de complexidade dos algoritmos a seguir? Justifique.

### Algorithm 1

```pseudo
for i ← 1; i < n; i ← i * 2 do
    stmt;
end
```

O índice parte de $1$ e **dobra** a cada iteração, $1, 2, 4, 8, \dots$, ou seja, $i = 2^k$ após $k$ iterações. O laço
para quando

$$
2^k \ge n \quad\Longrightarrow\quad k \ge \log_2 n
$$

logo o número de iterações cresce logaritmicamente.

> [!success] Complexidade
> $$ \Theta(\log n) $$

### Algorithm 2

```pseudo
for i ← 0; i < n; i++ do
    for j ← 1; j < n; j ← j * 2 do
        stmt;
    end
end
```

O laço externo executa $n$ vezes (incremento de $1$). Para cada $i$, o interno **dobra** $j$ e executa
enquanto $2^k < n$, ou seja, $\log_2 n$ vezes. Multiplicando os custos:

$$
T(n) = \underbrace{n}_{\text{externo}} \cdot \underbrace{\log_2 n}_{\text{interno}}
$$

> [!success] Complexidade
> $$ O(n \log n) $$

### Algorithm 3

```pseudo
p ← 0;
for i ← 1; i < n; i ← i * 2 do
    p++;
end
for j ← 1; j < p; j ← j * 2 do
    stmt;
end
```

O **primeiro** laço dobra $i$, executando $\log_2 n$ vezes, e deixa $p = \log_2 n$. O **segundo** laço dobra $j$
até $p$, executando $\log_2 p = \log_2(\log_2 n)$ vezes. Como os laços são **sequenciais**, somamos e fica o termo
dominante:

$$
T(n) = \underbrace{\log_2 n}_{\text{1º laço}} + \underbrace{\log_2 \log_2 n}_{\text{2º laço}}
$$

> [!success] Complexidade
> $$ O(\log n) $$

---

## Questão 02

> [!question] Enunciado
> Analise o tempo de execução no **melhor** e no **pior** caso. As variáveis $n$, $m$ e $vector$ são dados de entrada.

### Algorithm 4

```pseudo
sum ← 0;
for i ← 0; i < n; i++ do
    sum ← sum + i;
end
```

Um único laço executa exatamente $n$ vezes, sem desvios. O custo independe dos dados.

> [!success] Melhor caso · Pior caso
> $$ O(n) \qquad\qquad O(n) $$

### Algorithm 5

```pseudo
sum1 ← 0;
sum2 ← 0;
for i ← 0; i < n; i++ do
    sum1++;
    sum2 ← sum2 + i;
end
```

As duas operações no corpo são $\Theta(1)$ e o laço executa $n$ vezes. Não há ramificação dependente da entrada.

> [!success] Melhor caso · Pior caso
> $$ O(n) \qquad\qquad O(n) $$

### Algorithm 6

```pseudo
sum ← 0;
for i ← 0; i < n; i++ do
    if vector[i] % 2 == 0 then
        sum ← sum + vector[i];
    end
end
```

O `if` apenas decide se uma soma $\Theta(1)$ ocorre, mas o laço percorre os $n$ elementos em qualquer caso. O custo é
linear independentemente do conteúdo de $vector$.

> [!success] Melhor caso · Pior caso
> $$ O(n) \qquad\qquad O(n) $$

### Algorithm 7

```pseudo
sum ← 0;
for i ← 0; i < n; i++ do
    for j ← 0; j < m; j++ do
        sum++;
    end
end
```

Laço externo executa $n$ vezes; para cada $i$, o interno executa $m$ vezes. O corpo $\Theta(1)$ roda $n \cdot m$ vezes.

> [!success] Melhor caso · Pior caso
> $$ O(nm) \qquad\qquad O(nm) $$

### Algorithm 8

```pseudo
smaller ← 99999999;
for i ← 0; i < n; i++ do
    if vector[i] < smaller then
        smaller ← vector[i];
    end
end

if smaller < 0 then
    for i ← 0; i < n; i++ do
        smaller ← smaller * (i + 1);
    end
else
    if smaller > 0 then
        for i ← 0; i < n * n; i++ do
            print(smaller);
        end
    end
end
```

O primeiro laço encontra o menor elemento em $\Theta(n)$. Em seguida o custo depende do **sinal** de `smaller`:

- $\text{smaller} \le 0$: executa um laço de $n$ iterações $\Rightarrow$ total $\Theta(n)$. **(melhor caso)**
- $\text{smaller} > 0$: executa um laço de $n^2$ iterações $\Rightarrow$ total $\Theta(n^2)$. **(pior caso)**

> [!success] Melhor caso · Pior caso
> $$ O(n) \qquad\qquad O(n^2) $$

---

> [!summary] Resumo
> | Algoritmo | Melhor caso | Pior caso |
> |---|:-:|:-:|
> | 1 | - | $O(\log n)$ |
> | 2 | - | $O(n \log n)$ |
> | 3 | - | $O(\log n)$ |
> | 4 | $O(n)$ | $O(n)$ |
> | 5 | $O(n)$ | $O(n)$ |
> | 6 | $O(n)$ | $O(n)$ |
> | 7 | $O(nm)$ | $O(nm)$ |
> | 8 | $O(n)$ | $O(n^2)$ |
