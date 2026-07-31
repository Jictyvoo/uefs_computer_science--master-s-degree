# Lista de Exercícios 04 - Respostas

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

> [!info] Padrão de resolução
> Duas técnicas de prova são usadas aqui. Na **prova por indução** (Questão 01) seguimos o roteiro **(1)** caso base,
> **(2)** hipótese de indução, **(3)** passo indutivo e **(4)** conclusão. Na **prova por invariante de laço**
> (Questão 02) enunciamos uma propriedade que vale antes de cada iteração e mostramos as três etapas canônicas -
> **Inicialização**, **Manutenção** e **Término** - concluindo a corretude ao confrontar o invariante no término com a
> especificação (`output`) do algoritmo.

---

## Questão 01

> [!question] Enunciado
> Verifique através da Prova por Indução se as fórmulas fechadas encontradas nos exercícios 1 e 2 da Lista 3 estão
> corretas.

As fórmulas fechadas obtidas em [[list_03_answers]] foram:

| Exercício da Lista 3 | Recorrência | Fórmula fechada |
|---|---|---|
| 1a | $T(n) = T(n-1) + n$, com $T(1) = 1$ | $T(n) = \dfrac{n^2 + n}{2}$ |
| 1b | $T(n) = T(n/2) + 5$, com $T(1) = 1$ | $T(n) = 1 + 5\log_2 n$ |
| 1c | $T(n) = 2T(n/2) + c$, com $T(1) = 1$ | $T(n) = n + nc - c$ |
| 2 | $T(n) = T(n-1) + 1$, com $T(0) = 1$ | $T(n) = n + 1$ |

---

### a) $T(n) = \dfrac{n^2 + n}{2}$

**Caso base** $(n = 1)$ - pela recorrência $T(1) = 1$; pela fórmula:

$$
T(1) = \frac{1^2 + 1}{2} = \frac{2}{2} = 1 \quad\checkmark
$$

**Hipótese de Indução (H.I.)** - suponha que a fórmula vale para um $n \ge 1$ qualquer:

$$
T(n) = \frac{n^2 + n}{2}
$$

**Passo indutivo** - queremos mostrar que vale para $n + 1$. Pela recorrência, $T(n+1) = T(n) + (n+1)$, e aplicando a
H.I.:

$$
\begin{aligned}
T(n+1) &= \frac{n^2 + n}{2} + (n+1) \\
&= \frac{n^2 + n + 2n + 2}{2} \\
&= \frac{n^2 + 3n + 2}{2} \\
&= \frac{(n^2 + 2n + 1) + (n + 1)}{2} \\
&= \frac{(n+1)^2 + (n+1)}{2}
\end{aligned}
$$

que é exatamente a fórmula avaliada em $n+1$.

> [!check] A fórmula fechada $T(n) = \dfrac{n^2 + n}{2}$ está **correta**. $\blacksquare$

---

### b) $T(n) = 1 + 5\log_2 n$

A recorrência divide $n$ por $2$, então a indução é feita sobre as potências de dois, $n = 2^k$ com $k \ge 0$.

**Caso base** $(k = 0 \Rightarrow n = 1)$ - pela recorrência $T(1) = 1$; pela fórmula:

$$
T(1) = 1 + 5\log_2 1 = 1 + 5 \cdot 0 = 1 \quad\checkmark
$$

**Hipótese de Indução (H.I.)** - suponha que a fórmula vale para $n = 2^k$:

$$
T(n) = 1 + 5\log_2 n
$$

**Passo indutivo** - queremos mostrar que vale para $2n = 2^{k+1}$. Pela recorrência, $T(2n) = T(2n/2) + 5 = T(n) + 5$,
e aplicando a H.I.:

$$
\begin{aligned}
T(2n) &= \big(1 + 5\log_2 n\big) + 5 \\
&= 1 + 5\big(\log_2 n + 1\big) \qquad (\log_2 2 = 1) \\
&= 1 + 5\big(\log_2 n + \log_2 2\big) \\
&= 1 + 5\log_2 (2n)
\end{aligned}
$$

que é exatamente a fórmula avaliada em $2n$.

> [!check] A fórmula fechada $T(n) = 1 + 5\log_2 n$ está **correta**. $\blacksquare$

---

### c) $T(n) = n + nc - c$

Novamente a recorrência divide $n$ por $2$, então a indução é feita sobre $n = 2^k$ com $k \ge 0$.

**Caso base** $(k = 0 \Rightarrow n = 1)$ - pela recorrência $T(1) = 1$; pela fórmula:

$$
T(1) = 1 + 1 \cdot c - c = 1 \quad\checkmark
$$

**Hipótese de Indução (H.I.)** - suponha que a fórmula vale para $n = 2^k$:

$$
T(n) = n + nc - c
$$

**Passo indutivo** - queremos mostrar que vale para $2n = 2^{k+1}$. Pela recorrência,
$T(2n) = 2\,T(2n/2) + c = 2\,T(n) + c$, e aplicando a H.I.:

$$
\begin{aligned}
T(2n) &= 2\big(n + nc - c\big) + c \\
&= 2n + 2nc - 2c + c \\
&= 2n + (2n)c - c
\end{aligned}
$$

que é exatamente a fórmula avaliada em $2n$.

> [!check] A fórmula fechada $T(n) = n + nc - c$ está **correta**. $\blacksquare$

---

### d) $T(n) = n + 1$ (algoritmo `Sum(n)` da Questão 2)

**Caso base** $(n = 0)$ - pela recorrência $T(0) = 1$; pela fórmula:

$$
T(0) = 0 + 1 = 1 \quad\checkmark
$$

**Hipótese de Indução (H.I.)** - suponha que a fórmula vale para um $n \ge 0$ qualquer:

$$
T(n) = n + 1
$$

**Passo indutivo** - queremos mostrar que vale para $n + 1$. Pela recorrência, $T(n+1) = T(n) + 1$, e aplicando a H.I.:

$$
T(n+1) = (n + 1) + 1
$$

que é exatamente a fórmula avaliada em $n+1$.

> [!check] A fórmula fechada $T(n) = n + 1$ está **correta**. $\blacksquare$

---

## Questão 02

> [!question] Enunciado
> Determine o invariante de laço dos seguintes algoritmos e prove que o algoritmo está correto.

### Algorithm 1: Product

```pseudo
input : Two variables: a and b
output: The product between a and b

i ← 0;
p ← 0;
while i ≠ a do
    p ← p + b;
    i ← i + 1;
end
return p
```

> [!success] Invariante
> Antes de cada iteração do laço vale $p = i \cdot b$, com $0 \le i \le a$.

**Inicialização** - antes da primeira iteração $i = 0$ e $p = 0$, logo $p = 0 \cdot b = i \cdot b$. O invariante vale.

**Manutenção** - suponha $p = i \cdot b$ no início de uma iteração. O corpo faz $p' = p + b$ e $i' = i + 1$, então:

$$
p' = i \cdot b + b = (i + 1) \cdot b = i' \cdot b
$$

O invariante continua válido no início da próxima iteração.

**Término** - o laço para quando a condição $i \ne a$ é falsa, ou seja, $i = a$. Substituindo no invariante:

$$
p = a \cdot b
$$

que é exatamente o `output` especificado. O algoritmo é **correto**. $\blacksquare$

> [!warning] Condição de término
> A prova de corretude pressupõe que o laço termina. Como $i$ parte de $0$ e cresce de $1$ em $1$, ele só alcança $a$ se
> $a$ for um **inteiro não negativo**. Para $a < 0$ (ou não inteiro) o teste $i \ne a$ nunca é falso e o algoritmo entra
> em laço infinito - o correto seria usar `while i < a do`.

---

### Algorithm 2: Test

```pseudo
x ← 0;
i ← 0;
while i < 10 do
    x ← x + 1;
    i ← i + 1;
end
return x
```

> [!success] Invariante
> Antes de cada iteração do laço vale $x = i$, com $0 \le i \le 10$.

**Inicialização** - antes da primeira iteração $x = 0$ e $i = 0$, logo $x = i$. O invariante vale.

**Manutenção** - suponha $x = i$ no início de uma iteração. O corpo faz $x' = x + 1$ e $i' = i + 1$, então
$x' = i + 1 = i'$. O invariante continua válido.

**Término** - $i$ parte de $0$ e cresce de $1$ em $1$, logo o laço executa exatamente $10$ vezes e para com $i = 10$.
Substituindo no invariante:

$$
x = 10
$$

O algoritmo não depende de entrada alguma: ele **sempre** retorna a constante $10$, em tempo $\Theta(1)$. O algoritmo é
**correto** em relação a essa especificação. $\blacksquare$

---

### Algorithm 3: Potency

```pseudo
input : Two variables: x and n
output: The x^n

i ← 0;
p ← 1;
while i < n do
    p ← p * x;
    i ← i + 1;
end
return p
```

> [!success] Invariante
> Antes de cada iteração do laço vale $p = x^{i}$, com $0 \le i \le n$.

**Inicialização** - antes da primeira iteração $i = 0$ e $p = 1$, e como $x^0 = 1$, vale $p = x^{i}$.

**Manutenção** - suponha $p = x^{i}$ no início de uma iteração. O corpo faz $p' = p \cdot x$ e $i' = i + 1$, então:

$$
p' = x^{i} \cdot x = x^{i+1} = x^{i'}
$$

O invariante continua válido.

**Término** - o laço para quando $i < n$ é falso e, como $i$ cresce de $1$ em $1$ a partir de $0$, o término ocorre com
$i = n$. Substituindo no invariante:

$$
p = x^{n}
$$

que é exatamente o `output` especificado. Note que para $n = 0$ o laço não executa e o algoritmo retorna $p = 1 = x^0$,
também correto. O algoritmo é **correto** para todo $n \ge 0$. $\blacksquare$

---

### Algorithm 4: Fatorial

```pseudo
input : One variable: n
output: The n!

i ← 1;
fat ← 1;
while i ≤ n do
    fat ← fat * i;
    i ← i + 1;
end
return fat
```

> [!success] Invariante
> Antes de cada iteração do laço vale $fat = (i - 1)!$, com $1 \le i \le n + 1$.

**Inicialização** - antes da primeira iteração $i = 1$ e $fat = 1$. Como $(i-1)! = 0! = 1$, o invariante vale.

**Manutenção** - suponha $fat = (i-1)!$ no início de uma iteração. O corpo faz $fat' = fat \cdot i$ e $i' = i + 1$,
então:

$$
fat' = (i-1)! \cdot i = i! = (i' - 1)!
$$

O invariante continua válido.

**Término** - o laço para quando $i \le n$ é falso e, como $i$ cresce de $1$ em $1$ a partir de $1$, o término ocorre
com $i = n + 1$. Substituindo no invariante:

$$
fat = \big((n+1) - 1\big)! = n!
$$

que é exatamente o `output` especificado. Para $n = 0$ o laço nem executa e o retorno é $1 = 0!$, também correto. O
algoritmo é **correto** para todo $n \ge 0$. $\blacksquare$

---

### Algorithm 5: Sum

```pseudo
input : A vector v[0..n - 1]
output: The sum of vector's values

sum ← 0;
for i ← 0; i < n - 1; i++ do
    sum ← sum + v[i];
end
return sum;
```

> [!success] Invariante
> Antes de cada iteração do laço vale $sum = \displaystyle\sum_{j=0}^{i-1} v[j]$, com $0 \le i \le n - 1$.

**Inicialização** - antes da primeira iteração $i = 0$ e $sum = 0$. O somatório $\sum_{j=0}^{-1} v[j]$ é vazio e vale
$0$, logo o invariante vale.

**Manutenção** - suponha $sum = \sum_{j=0}^{i-1} v[j]$ no início de uma iteração. O corpo faz $sum' = sum + v[i]$ e
$i' = i + 1$, então:

$$
sum' = \sum_{j=0}^{i-1} v[j] + v[i] = \sum_{j=0}^{i} v[j] = \sum_{j=0}^{i'-1} v[j]
$$

O invariante continua válido.

**Término** - o laço para quando $i < n - 1$ é falso, ou seja, com $i = n - 1$. Substituindo no invariante:

$$
sum = \sum_{j=0}^{n-2} v[j]
$$

> [!warning] O algoritmo está **incorreto** - erro de off-by-one
> No término temos a soma de $v[0]$ até $v[n-2]$, isto é, apenas os $n-1$ primeiros elementos. O último elemento
> $v[n-1]$ **nunca** é somado, então o invariante no término **não** coincide com o `output` especificado
> ("the sum of vector's values"), que exigiria $\sum_{j=0}^{n-1} v[j]$.
>
> A correção é trocar a condição de parada para `i < n`:
> ```pseudo
> sum ← 0;
> for i ← 0; i < n; i++ do
>     sum ← sum + v[i];
> end
> return sum;
> ```
> Com essa condição o laço termina com $i = n$ e o invariante fornece $sum = \sum_{j=0}^{n-1} v[j]$, exatamente a
> especificação. $\blacksquare$

---

### Algorithm 6: Equal

```pseudo
input : A natural number c
output: y that is equal c

x ← c;
y ← 0;
while x > 0 do
    x ← x - 1;
    y ← y + 1;
end
return y
```

> [!success] Invariante
> Antes de cada iteração do laço vale $x + y = c$, com $x \ge 0$.

**Inicialização** - antes da primeira iteração $x = c$ e $y = 0$, logo $x + y = c + 0 = c$. Como $c$ é natural, também
vale $x \ge 0$.

**Manutenção** - suponha $x + y = c$ no início de uma iteração. O corpo só executa se $x > 0$, e faz $x' = x - 1$ e
$y' = y + 1$, então:

$$
x' + y' = (x - 1) + (y + 1) = x + y = c
$$

Além disso, como $x > 0$ e $x$ é inteiro, $x' = x - 1 \ge 0$. O invariante continua válido.

**Término** - $x$ parte de $c \ge 0$ e decresce exatamente $1$ por iteração, logo o laço termina após $c$ iterações com
$x = 0$. Substituindo no invariante:

$$
0 + y = c \quad\Longrightarrow\quad y = c
$$

que é exatamente o `output` especificado. O algoritmo é **correto** para todo $c$ natural. $\blacksquare$

---

> [!summary] Resumo
> | Algoritmo | Invariante de laço | Valor no término | Correto? |
> |---|---|:-:|:-:|
> | 1 - `Product` | $p = i \cdot b$ | $p = a \cdot b$ | Sim, se $a \in \mathbb{N}$ |
> | 2 - `Test` | $x = i$ | $x = 10$ | Sim |
> | 3 - `Potency` | $p = x^{i}$ | $p = x^{n}$ | Sim |
> | 4 - `Fatorial` | $fat = (i-1)!$ | $fat = n!$ | Sim |
> | 5 - `Sum` | $sum = \sum_{j=0}^{i-1} v[j]$ | $sum = \sum_{j=0}^{n-2} v[j]$ | **Não** - falta $v[n-1]$ |
> | 6 - `Equal` | $x + y = c$ | $y = c$ | Sim |
