# Primeira Avaliação - Respostas

**PGCC006 - Análise e Projeto de Algoritmos (2026)**  
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

## Questão 01 (2,5)

> [!question] Enunciado
> É possível que um algoritmo tenha, ao mesmo tempo, tempo de execução $\Omega(n^3)$ e $O(n^2\log n)$ no pior caso? Justifique.

Não. Se o tempo de execução $T(n)$ fosse simultaneamente $\Omega(n^3)$ e $O(n^2\log n)$, existiriam constantes positivas $c_1,c_2$ e um $n_0$ tais que, para todo $n\ge n_0$,

$$
 c_1n^3\le T(n)\le c_2n^2\log n.
$$

Isso implicaria $n\le(c_2/c_1)\log n$, o que é falso para $n$ suficientemente grande, pois $n/\log n\to\infty$. Logo, as duas cotas não podem valer simultaneamente.

## Questão 02 (2,5)

> [!question] Enunciado
> Utilizando invariante de laço, prove que o seguinte algoritmo está correto.
>
> **Algorithm 1: `Largest`**
>
> ```txt
> input: List of items L = [0..n-1]
> output: The largest item in L
>
> largest <- L[0];
> i <- 1;
> while i < n do
>     if L[i] > largest then
>         largest <- L[i];
>     end
>     i <- i + 1
> return largest
> ```

O invariante é: no início de cada iteração, `largest` é o maior item de `L[0..i-1]`.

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

**Pré-condição:** $n\ge1$.

Inicialização: antes da primeira iteração, $i=1$ e `largest = L[0]`; portanto, `largest` é o maior item de `L[0..i-1]`.

Manutenção: a cada iteração, se `L[i]` for maior que `largest`, o algoritmo atualiza `largest`. Depois, incrementa $i$. Assim, `largest` passa a ser o maior item de `L[0..i-1]` para a próxima iteração.

Término: quando o laço termina, $i=n$. Pelo invariante, `largest` é o maior item de `L[0..n-1]`, então o algoritmo retorna o maior item da lista.

Complexidade: $\Theta(n)$ tempo e $\Theta(1)$ espaço adicional.

## Questão 03 (3,0)

> [!question] Enunciado
> Defina a relação de recorrência do Algoritmo 2 (considere cada instrução com custo $\Theta(1)$).
>
> **Algoritmo 2: `Test(n)`**
>
> ```text
> if n > 0 then
>     print(n);
>     Test(n - 1);
>     Test(n - 1);
> end
> ```
>
> **a. (1,5)** Aplique o método da substituição para encontrar a fórmula fechada e determine a complexidade do algoritmo.
>
> **b. (1,5)** Prove que a fórmula fechada encontrada está correta usando indução matemática.

A relação de recorrência é $T(n)=2T(n-1)+c$ para $n>0$, com $T(0)=d$, onde $c,d=\Theta(1)$ representam os custos constantes. Desenvolvendo por substituição:

$$
T(n)=2^kT(n-k)+c(2^k-1).
$$

Tomando $k=n$:

$$
T(n)=2^nd+c(2^n-1)=(d+c)2^n-c.
$$

Logo, $T(n)\in\Theta(2^n)$. A fórmula também pode ser provada por indução: para $n=0$, ela resulta em $T(0)=d$. Supondo que $T(n-1)=(d+c)2^{n-1}-c$, temos

$$
T(n)=2T(n-1)+c=2\big((d+c)2^{n-1}-c\big)+c=(d+c)2^n-c.
$$

## Questão 04 (2,0)

> [!question] Enunciado
> Use o Teorema Mestre para calcular o limite assintótico da seguinte recorrência:
>
> $$T(n)=T(n/3)+n.$$
>
> 1. Se $f(n)\in O(n^{\log_b a-\varepsilon})$ para alguma constante $\varepsilon>0$, então $T(n)\in\Theta(n^{\log_b a})$.
> 2. Se $f(n)\in\Theta(n^{\log_b a})$, então $T(n)\in\Theta(n^{\log_b a}\log n)$.
> 3. Se $f(n)\in\Omega(n^{\log_b a+\varepsilon})$ para alguma constante $\varepsilon>0$ e se $a f(n/b)\le c f(n)$ para alguma constante $c<1$ e para todo $n$ suficientemente grande, então $T(n)\in\Theta(f(n))$.

Temos $a=1$, $b=3$ e $f(n)=n$. Como $\log_3 1=0$, escolhemos $\varepsilon=1/2$ e obtemos $f(n)=n\in\Omega(n^{1/2})$. Além disso,

$$
a f(n/b)=f(n/3)=n/3\le c f(n),
$$

para $c=1/3<1$. Portanto, a terceira condição do Teorema Mestre se aplica e

$$
T(n)\in\Theta(f(n))=\Theta(n).
$$

