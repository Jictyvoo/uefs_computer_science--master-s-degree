# Lista de Exercícios 01

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

---

## Questão 01

Qual o grau de complexidade dos seguintes algoritmos? Justifique sua resposta.

### Algorithm 1

```pseudo
for i ← 1; i < n; i ← i * 2 do
    stmt;
end
```

**Complexidade:**
$$
O(\log n)
$$

---

### Algorithm 2

```pseudo
for i ← 0; i < n; i++ do
    for j ← 1; j < n; j ← j * 2 do
        stmt;
    end
end
```

**Complexidade:**
$$
O(n \log n)
$$

---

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

**Complexidade:**
$$
O(\log n)
$$

---

## Questão 02

Para cada um dos seguintes trechos de código, analise o tempo estimado de execução no melhor e no
pior caso. Considere que as variáveis **n**, **m** e **vector** sejam dados de entrada.

---

### Algorithm 4

```pseudo
sum ← 0;

for i ← 0; i < n; i++ do
    sum ← sum + i;
end
```

* Melhor caso:
  $$
  O(n)
  $$

* Pior caso:
  $$
  O(n)
  $$

---

### Algorithm 5

```pseudo
sum1 ← 0;
sum2 ← 0;

for i ← 0; i < n; i++ do
    sum1++;
    sum2 ← sum2 + i;
end
```

* Melhor caso:
  $$
  O(n)
  $$

* Pior caso:
  $$
  O(n)
  $$

---

### Algorithm 6

```pseudo
sum ← 0;

for i ← 0; i < n; i++ do
    if vector[i] % 2 == 0 then
        sum ← sum + vector[i];
    end
end
```

* Melhor caso:
  $$
  O(n)
  $$

* Pior caso:
  $$
  O(n)
  $$

---

### Algorithm 7

```pseudo
sum ← 0;

for i ← 0; i < n; i++ do
    for j ← 0; j < m; j++ do
        sum++;
    end
end
```

* Melhor caso:
  $$
  O(nm)
  $$

* Pior caso:
  $$
  O(nm)
  $$

---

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

* Melhor caso:
  $$
  O(n)
  $$

* Pior caso:
  $$
  O(n^2)
  $$
