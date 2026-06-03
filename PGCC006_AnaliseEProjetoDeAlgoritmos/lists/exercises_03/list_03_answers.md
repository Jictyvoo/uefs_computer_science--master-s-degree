# Lista de Exercícios 03 - Respostas

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

> [!info] Padrão de resolução
> Para cada recorrência seguimos o roteiro de sala: **(1)** expansão pelo método da substituição, **(2)** identificação
> do padrão para $k$ termos, **(3)** determinação de $k$ no caso base, **(4)** fórmula fechada, **(5)** prova por
> indução matemática da fórmula e **(6)** classificação assintótica.

---

## Questão 01

> [!question] Enunciado
> Aplique o método da substituição nas recorrências e determine a complexidade.

### a) $T(n) = T(n-1) + n$, com $T(1) = 1$

**Expansão**

$$
\begin{aligned}
T(n) &= T(n-1) + n \\
&= T(n-2) + (n-1) + n \\
&= T(n-3) + (n-2) + (n-1) + n \\
&\;\;\vdots \\
&= T(n-k) + \sum_{i=0}^{k-1} (n-i)
\end{aligned}
$$

**Determinação de $k$** - o caso base $T(1)$ é atingido quando $n - k = 1 \Rightarrow k = n - 1$.

**Fórmula fechada** - somando $1 + 2 + \cdots + n$:

$$
T(n) = \sum_{i=1}^{n} i = \frac{n^2 + n}{2}
$$

> [!note]- Prova por indução - $T(n) = \dfrac{n^2 + n}{2}$
> **Caso base** $(n = 1)$:
> $$
> T(1) = \frac{1^2 + 1}{2} = \frac{2}{2} = 1 \quad\checkmark
> $$
>
> **Hipótese de Indução (H.I.)** - suponha verdadeiro para $k$:
> $$
> T(k) = \frac{k^2 + k}{2}
> $$
>
> **Passo indutivo** - sabemos que $T(k+1) = T(k) + (k+1)$. Pela H.I.:
> $$
> \begin{aligned}
> T(k+1) &= \frac{k^2 + k}{2} + (k+1) \\
> &= \frac{k^2 + k + 2k + 2}{2} \\
> &= \frac{k^2 + 3k + 2}{2} \\
> &= \frac{(k+1)^2 + (k+1)}{2}
> \end{aligned}
> $$
> Como queríamos demonstrar. $\blacksquare$

**Complexidade**

$$
T(n) = \frac{n^2 + n}{2} \in \Theta(n^2)
$$

---

### b) $T(n) = T(n/2) + 5$, com $T(1) = 1$

**Expansão**

$$
\begin{aligned}
T(n) &= T(n/2) + 5 \\
&= T(n/4) + 5 + 5 \\
&= T(n/8) + 5 + 5 + 5 \\
&\;\;\vdots \\
&= T(n/2^k) + 5k
\end{aligned}
$$

**Determinação de $k$** - o caso base é atingido
quando $\dfrac{n}{2^k} = 1 \Rightarrow 2^k = n \Rightarrow k = \log_2 n$.

**Fórmula fechada**

$$
T(n) = T(1) + 5\log_2 n = 1 + 5\log_2 n
$$

> [!note]- Prova por indução - $T(n) = 1 + 5\log_2 n$
> **Caso base** $(n = 1)$:
> $$
> T(1) = 1 + 5\log_2 1 = 1 + 5 \cdot 0 = 1 \quad\checkmark
> $$
>
> **Hipótese de Indução (H.I.)**:
> $$
> T(k) = 1 + 5\log_2 k
> $$
>
> **Passo indutivo** - sabemos que $T(k) = T(k/2) + 5$. Pela H.I.:
> $$
> \begin{aligned}
> T(k) &= \big(1 + 5\log_2(k/2)\big) + 5 \\
> &= 1 + 5(\log_2 k - \log_2 2) + 5 \\
> &= 1 + 5\log_2 k - 5 + 5 \qquad (\log_2 2 = 1)\\
> &= 1 + 5\log_2 k
> \end{aligned}
> $$
> Como queríamos demonstrar. $\blacksquare$

**Complexidade**

$$
T(n) = 1 + 5\log_2 n \in \Theta(\log n)
$$

---

### c) $T(n) = 2T(n/2) + c$, com $T(1) = 1$

**Expansão**

$$
\begin{aligned}
T(n) &= 2T(n/2) + c \\
&= 2\big[2T(n/4) + c\big] + c = 4T(n/4) + 3c \\
&= 4\big[2T(n/8) + c\big] + 3c = 8T(n/8) + 7c \\
&= 8\big[2T(n/16) + c\big] + 7c = 16T(n/16) + 15c \\
&\;\;\vdots \\
&= 2^k\, T(n/2^k) + (2^k - 1)\,c
\end{aligned}
$$

**Determinação de $k$** - o caso base é atingido
quando $\dfrac{n}{2^k} = 1 \Rightarrow n = 2^k \Rightarrow k = \log_2 n$.

**Fórmula fechada** - substituindo $2^k = n$ e $T(1) = 1$:

$$
\begin{aligned}
T(n) &= n\, T(1) + (n - 1)c \\
&= n + nc - c
\end{aligned}
$$

> [!note]- Prova por indução - $T(n) = n + nc - c$
> **Caso base** $(n = 1)$:
> $$
> T(1) = 1 + 1 \cdot c - c = 1 \quad\checkmark
> $$
>
> **Hipótese de Indução (H.I.)**:
> $$
> T(k) = k + kc - c
> $$
>
> **Passo indutivo** - sabemos que $T(n) = 2T(n/2) + c$. Pela H.I.:
> $$
> \begin{aligned}
> T(k) &= 2\left(\frac{k}{2} + \frac{k}{2}c - c\right) + c \\
> &= k + kc - 2c + c \\
> &= k + kc - c
> \end{aligned}
> $$
> Como queríamos demonstrar. $\blacksquare$

**Complexidade**

$$
T(n) = n + nc - c \in \Theta(n)
$$

---

## Questão 02

> [!question] Enunciado
> Defina a recorrência do algoritmo `Sum(n)` (cada instrução com custo $\Theta(1)$), aplique o método da substituição e
> determine a complexidade.
> ```pseudo
> if n == 0 then
>     return 0;
> else
>     return n + Sum(n-1);
> end
> ```

**Recorrência** - uma chamada faz trabalho constante e uma chamada recursiva sobre $n-1$:

$$
T(n) =
\begin{cases}
1 & \text{se } n = 0 \\
T(n-1) + 1 & \text{se } n > 0
\end{cases}
$$

**Expansão**

$$
\begin{aligned}
T(n) &= T(n-1) + 1 \\
&= T(n-2) + 2 \\
&= T(n-3) + 3 \\
&\;\;\vdots \\
&= T(n-k) + k
\end{aligned}
$$

**Determinação de $k$** - o caso base $T(0)$ é atingido quando $n - k = 0 \Rightarrow k = n$.

**Fórmula fechada**

$$
T(n) = T(0) + n = 1 + n
$$

> [!note]- Prova por indução - $T(n) = n + 1$
> **Caso base** $(n = 0)$: $T(0) = 0 + 1 = 1$ $\quad\checkmark$
>
> **H.I.**: $T(k) = k + 1$.
>
> **Passo indutivo**:
> $$
> T(k+1) = T(k) + 1 = (k + 1) + 1 = (k+1) + 1
> $$
> Como queríamos demonstrar. $\blacksquare$

**Complexidade**

$$
T(n) = n + 1 \in \Theta(n)
$$

---

## Questão 03

> [!question] Enunciado
> Usando **Árvore de Recursão**, encontre a complexidade do algoritmo `Test(n)`.
> ```pseudo
> if n > 0 then
>     for i ← 0; i < n; i++ do
>         print(n);
>     end
>     Test(n-1);
> end
> ```

**Recorrência** - o laço executa $n$ vezes (custo $n$) e há uma chamada recursiva sobre $n-1$:

$$
T(n) = T(n-1) + n
$$

**Árvore de recursão** - sem ramificação (um único filho por nível), o trabalho não-recursivo decresce de $n$ até $1$:

$$
\begin{aligned}
\text{nível } 0 &: \quad n \\
\text{nível } 1 &: \quad n-1 \\
\text{nível } 2 &: \quad n-2 \\
&\;\;\vdots \\
\text{nível } n-1 &: \quad 1
\end{aligned}
$$

**Custo total** - somando o trabalho de todos os níveis:

$$
T(n) = \sum_{i=1}^{n} i = \frac{n(n+1)}{2} = \frac{n^2 + n}{2}
$$

**Complexidade**

$$
T(n) = \frac{n^2 + n}{2} \in \Theta(n^2)
$$

---

## Questão 04

> [!question] Enunciado
> Use o **Teorema Mestre** para calcular o limite assintótico. Se não for aplicável, indique. Forma
> geral: $T(n) = a\,T(n/b) + f(n)$, comparando $f(n)$ com $n^{\log_b a}$.

### a) $T(n) = 4T(n/2) + n$

$a = 4,\ b = 2 \Rightarrow n^{\log_2 4} = n^2$. Como $f(n) = n = O(n^{2 - \varepsilon})$:

$$
\boxed{\;\text{Caso 1} \Rightarrow T(n) \in \Theta(n^2)\;}
$$

### b) $T(n) = 4T(n/2) + n^2$

$a = 4,\ b = 2 \Rightarrow n^{\log_2 4} = n^2$. Como $f(n) = n^2 = \Theta(n^2)$:

$$
\boxed{\;\text{Caso 2} \Rightarrow T(n) \in \Theta(n^2 \log n)\;}
$$

### c) $T(n) = 4T(n/2) + n^3$

$a = 4,\ b = 2 \Rightarrow n^{\log_2 4} = n^2$. Como $f(n) = n^3 = \Omega(n^{2 + \varepsilon})$ e vale a
regularidade $4\,(n/2)^3 = \tfrac{1}{2}n^3 \le c\,n^3$ com $c = \tfrac{1}{2} < 1$:

$$
\boxed{\;\text{Caso 3} \Rightarrow T(n) \in \Theta(n^3)\;}
$$

### d) $T(n) = 3T(n/5) + n\log n$

$a = 3,\ b = 5 \Rightarrow n^{\log_5 3} \approx n^{0{,}683}$. Como $f(n) = n\log n = \Omega(n^{0{,}683 + \varepsilon})$
e a regularidade $3\,\tfrac{n}{5}\log\tfrac{n}{5} = \tfrac{3}{5}\,n\log\tfrac{n}{5} \le \tfrac{3}{5}\,n\log n$ vale:

$$
\boxed{\;\text{Caso 3} \Rightarrow T(n) \in \Theta(n\log n)\;}
$$

### e) $T(n) = 3T(n/4) + n\log n$

$a = 3,\ b = 4 \Rightarrow n^{\log_4 3} \approx n^{0{,}792}$. Como $f(n) = n\log n = \Omega(n^{0{,}792 + \varepsilon})$
e a regularidade $3\,\tfrac{n}{4}\log\tfrac{n}{4} = \tfrac{3}{4}\,n\log\tfrac{n}{4} \le \tfrac{3}{4}\,n\log n$ vale:

$$
\boxed{\;\text{Caso 3} \Rightarrow T(n) \in \Theta(n\log n)\;}
$$

---

> [!summary] Resumo
> | Recorrência | Fórmula fechada / Limite | Complexidade |
> |---|---|---|
> | 1a - $T(n-1) + n$ | $\dfrac{n^2 + n}{2}$ | $\Theta(n^2)$ |
> | 1b - $T(n/2) + 5$ | $1 + 5\log_2 n$ | $\Theta(\log n)$ |
> | 1c - $2T(n/2) + c$ | $n + nc - c$ | $\Theta(n)$ |
> | 2 - `Sum(n)` | $n + 1$ | $\Theta(n)$ |
> | 3 - `Test(n)` | $\dfrac{n^2 + n}{2}$ | $\Theta(n^2)$ |
> | 4a - $4T(n/2) + n$ | Caso 1 | $\Theta(n^2)$ |
> | 4b - $4T(n/2) + n^2$ | Caso 2 | $\Theta(n^2 \log n)$ |
> | 4c - $4T(n/2) + n^3$ | Caso 3 | $\Theta(n^3)$ |
> | 4d - $3T(n/5) + n\log n$ | Caso 3 | $\Theta(n\log n)$ |
> | 4e - $3T(n/4) + n\log n$ | Caso 3 | $\Theta(n\log n)$ |
