# Lista de Exercícios 03

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

---

## Questão 01

Aplique o método da substituição nas seguintes relações de recorrência e determine a complexidade.

a.
$$
T(n) =
\begin{cases}
1 & \text{se } n = 1 \\
T(n - 1) + n & \text{se } n > 1
\end{cases}
$$

b.
$$
T(n) =
\begin{cases}
1 & \text{se } n = 1 \\
T(n/2) + 5 & \text{se } n > 1
\end{cases}
$$

c.
$$
T(n) =
\begin{cases}
1 & \text{se } n = 1 \\
2T(n/2) + c & \text{se } n > 1
\end{cases}
$$

---

## Questão 02

Defina a relação de recorrência do seguinte algoritmo (considere cada instrução com custo $\Theta(1)$). Aplique o
método da substituição e determine a complexidade do algoritmo.

### Algorithm 1: Sum(n)

```pseudo
if n == 0 then
    return 0;
else
    return n + Sum(n-1);
end
```

---

## Questão 03

Usando Árvore de Recursão encontre a complexidade do seguinte algoritmo:

### Algorithm 2: Test(n)

```pseudo
if n > 0 then
    for i ← 0; i < n; i ← i++ do
        print(n);
    end
    Test(n-1);
else
end
```

---

## Questão 04

Use o Teorema Mestre para calcular o limite assintótico das seguintes recorrências. Se não for possível aplicar o
teorema, somente indique que não é possível.

a. $T(n) = 4T\left(\frac{n}{2}\right) + n$

b. $T(n) = 4T\left(\frac{n}{2}\right) + n^2$

c. $T(n) = 4T\left(\frac{n}{2}\right) + n^3$

d. $T(n) = 3T\left(\frac{n}{5}\right) + n \log n$

e. $T(n) = 3T\left(\frac{n}{4}\right) + n \log n$
