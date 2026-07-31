# Lista de Exercícios 04

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

---

## Questão 01

Verifique através da Prova por Indução se as fórmulas fechadas encontradas nos exercícios 1 e 2 da Lista 3 estão
corretas.

---

## Questão 02

Determine o invariante de laço dos seguintes algoritmos e prove que o algoritmo está correto.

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
