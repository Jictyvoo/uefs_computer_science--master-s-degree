# Primeira Avaliação - Análise e Projeto de Algoritmos

**PGCC006 - Análise e Projeto de Algoritmos (2026)**  
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

## Questão 01 (2,5)

É possível que um algoritmo tenha, ao mesmo tempo, tempo de execução $\Omega(n^3)$ e $O(n^2\log n)$ no pior caso? Justifique.

## Questão 02 (2,5)

Utilizando invariante de laço, prove que o seguinte algoritmo está correto.

**Algorithm 1: `Largest`**

```txt
input: List of items L = [0..n-1]
output: The largest item in L

largest <- L[0];
i <- 1;
while i < n do
    if L[i] > largest then
        largest <- L[i];
    end
    i <- i + 1
return largest
```

## Questão 03 (3,0)

Defina a relação de recorrência do Algoritmo 2 (considere cada instrução com custo $\Theta(1)$).

**Algorithm 2: `Test(n)`**

```text
if n > 0 then
    print(n);
    Test(n - 1);
    Test(n - 1);
end
```

**a. (1,5)** Aplique o método da substituição para encontrar a fórmula fechada e determine a complexidade do algoritmo.

**b. (1,5)** Prove que a fórmula fechada encontrada está correta usando indução matemática.

## Questão 04 (2,0)

Use o Teorema Mestre para calcular o limite assintótico da seguinte recorrência:

$$
T(n)=T(n/3)+n
$$

1. Se $f(n)\in O(n^{\log_b a-\varepsilon})$ para alguma constante $\varepsilon>0$, então $T(n)\in\Theta(n^{\log_b a})$.
2. Se $f(n)\in\Theta(n^{\log_b a})$, então $T(n)\in\Theta(n^{\log_b a}\log n)$.
3. Se $f(n)\in\Omega(n^{\log_b a+\varepsilon})$ para alguma constante $\varepsilon>0$ e se $a f(n/b)\le c f(n)$ para alguma constante $c<1$ e todo $n$ suficientemente grande, então $T(n)\in\Theta(f(n))$.
