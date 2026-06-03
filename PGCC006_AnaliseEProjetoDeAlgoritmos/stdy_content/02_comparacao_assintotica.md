# Comparação Assintótica de Funções

> Esta seção apresenta os fundamentos da comparação assintótica de funções e as principais notações utilizadas na
> análise de algoritmos: Big O, Big Ω e Big Θ. O objetivo é compreender como comparar algoritmos independentemente de
> constantes, linguagem de programação ou hardware, focando apenas em sua taxa de crescimento para entradas muito grandes.

---

# Motivação

Considere dois algoritmos com custos:

$$
f(n)=n^2+10
$$

e

$$
g(n)=100n^2
$$

Para valores pequenos de $n$, a diferença entre eles parece significativa.

Por exemplo:

| n  | $f(n)$ | $g(n)$ |
|----|--------|--------|
| 10 | 110    | 10000  |
| 20 | 410    | 40000  |
| 50 | 2510   | 250000 |

À primeira vista, parece que $g(n)$ é muito pior.

No entanto, ambos crescem proporcionalmente a:

$$
n^2
$$

Quando analisamos apenas a taxa de crescimento, ambos pertencem à mesma classe de complexidade.

Essa é a ideia central da análise assintótica.

---

# Crescimento Assintótico

A análise assintótica preocupa-se apenas com o comportamento das funções quando:

$$
n \to \infty
$$

Isso significa que:

* constantes são ignoradas;
* termos menos significativos são ignorados;
* apenas o crescimento dominante importa.

Por exemplo:

$$
n^2
$$

$$
100n^2
$$

$$
9999999n^2
$$

$$
n^2 + 10
$$

Todas possuem exatamente a mesma taxa de crescimento.

Portanto:

$$
\Theta(n^2)
$$

---

# Dominância Assintótica

## Definição

Dizemos que uma função $f(n)$ domina assintoticamente uma função $g(n)$ se existe uma constante positiva $c$ tal que:

$$
g(n) \le c \cdot f(n)
$$

para valores suficientemente grandes de $n$.

## Intuição

Imagine uma corrida entre duas funções.

Se eventualmente uma delas sempre permanece acima da outra, então ela domina a outra assintoticamente.

O que acontece antes desse ponto não é relevante para a análise assintótica.

---

# Notação Big O

## O que representa?

A notação Big O representa um limite superior assintótico.

Ela responde à pergunta:

> Qual é o crescimento máximo dessa função?

---

## Definição Formal

Uma função $f(n)$ pertence a:

$$
O(g(n))
$$

se existirem constantes positivas $c$ e $n_0$ tais que:

$$
f(n) \le c \cdot g(n)
$$

para todo:

$$
n \ge n_0
$$

---

## Exemplo

Considere:

$$
f(n)=2n^2+30n+400
$$

e

$$
g(n)=n^2
$$

Queremos provar que:

$$
f(n)=O(n^2)
$$

---

### Passo 1

Observe que:

$$
30n \le 30n^2
$$

quando:

$$
n \ge 1
$$

---

### Passo 2

Também temos:

$$
400 \le 400n^2
$$

quando:

$$
n \ge 1
$$

---

### Passo 3

Substituindo:

$$
2n^2+30n+400
\le
2n^2+30n^2+400n^2
$$

# $$

432n^2
$$

Logo:

$$
f(n)\le432n^2
$$

Portanto:

$$
f(n)=O(n^2)
$$

com:

$$
c=432
$$

e

$$
n_0=1
$$

---

# Exemplo de Função que Não é O(g(n))

Considere:

$$
f(n)=n^2-100n
$$

e

$$
g(n)=200n
$$

Queremos verificar se:

$$
f(n)=O(g(n))
$$

Substituindo:

$$
n^2-100n \le 200cn
$$

Dividindo por $n$:

$$
n-100 \le 200c
$$

Mas o lado esquerdo cresce indefinidamente.

Nenhuma constante fixa $c$ consegue satisfazer essa desigualdade.

Portanto:

$$
n^2-100n \notin O(n)
$$

---

# Interpretação Intuitiva de Big O

Imagine uma busca sequencial.

Se um vetor possui:

$$
n
$$

elementos, no pior caso o algoritmo verifica todos eles.

Logo:

$$
T(n)=n
$$

Portanto:

$$
T(n)=O(n)
$$

---

# Operações com Big O

## Multiplicação por Constante

$$
cO(f(n)) = O(f(n))
$$

---

## Soma

$$
O(f(n))+O(f(n))
===============

O(f(n))
$$

---

## Máximo

$$
O(f(n))+O(g(n))
===============

O(\max(f(n),g(n)))
$$

---

## Produto

$$
O(f(n))O(g(n))
==============

O(f(n)g(n))
$$

---

# Exemplo de Combinação

Suponha um algoritmo composto por:

* trecho A: $O(n)$
* trecho B: $O(n^2)$
* trecho C: $O(n\log n)$

O custo total é:

$$
O(n)+O(n^2)+O(n\log n)
$$

O termo dominante é:

$$
n^2
$$

Portanto:

$$
O(n^2)
$$

---

# Notação Big Ω

## O que representa?

Big Ω representa um limite inferior assintótico.

Ela responde à pergunta:

> Qual é o crescimento mínimo garantido?

---

## Definição Formal

Uma função pertence a:

$$
\Omega(g(n))
$$

se existirem constantes positivas $c$ e $n_0$ tais que:

$$
f(n)\ge c\cdot g(n)
$$

para todo:

$$
n\ge n_0
$$

---

## Exemplos

### Exemplo 1

$$
n^4 \in \Omega(n^3)
$$

pois:

$$
n^4 \ge n^3
$$

para:

$$
n \ge 1
$$

---

### Exemplo 2

$$
n! \in \Omega(2^n)
$$

A função fatorial cresce mais rapidamente que a exponencial.

---

### Exemplo 3

$$
n \in \Omega(1)
$$

Toda função linear cresce acima de uma constante.

---

# Notação Big Θ

## O que representa?

Big Θ representa um limite assintoticamente exato.

Ela fornece simultaneamente:

* limite superior;
* limite inferior.

---

## Definição Formal

Uma função pertence a:

$$
\Theta(g(n))
$$

se existirem constantes positivas:

$$
c_1,\ c_2,\ n_0
$$

tais que:

$$
c_1g(n)\le f(n)\le c_2g(n)
$$

para:

$$
n\ge n_0
$$

---

## Relação com O e Ω

Uma das propriedades mais importantes:

$$
f(n)\in\Theta(g(n))
\iff
f(n)\in O(g(n))
\land
f(n)\in\Omega(g(n))
$$

Ou seja:

* pertence a O;
* pertence a Ω;

logo:

* pertence a Θ.

---

# Exemplo

Considere:

$$
f(n)=3n^2+7n+10
$$

Podemos mostrar que:

$$
f(n)=O(n^2)
$$

e

$$
f(n)=\Omega(n^2)
$$

Portanto:

$$
f(n)=\Theta(n^2)
$$

---

# Comparando Algoritmos

Suponha dois algoritmos:

## Algoritmo A

$$
f(n)=n\log n
$$

## Algoritmo B

$$
g(n)=n^2
$$

Como:

$$
n\log n < n^2
$$

para valores grandes de $n$,

o algoritmo A é mais eficiente.

---

# Hierarquia de Crescimento

A ordem clássica é:

$$
1
<
\log n
<
\sqrt n
<
n
<
n\log n
<
n^2
<
n^3
<
2^n
<
3^n
<
n!
$$

Cada função domina todas as anteriores.

---

# Limites Superiores e Inferiores

## Para a função n

São verdadeiras as afirmações:

$$
n \in O(n)
$$

$$
n \in O(n^2)
$$

$$
n \in O(n^3)
$$

$$
n \in O(2^n)
$$

Todas são verdadeiras.

Porém, a informação mais útil é:

$$
n \in \Theta(n)
$$

---

# Erro Comum: Big O Não Significa Pior Caso

Um erro muito frequente é acreditar que:

* Big O = pior caso
* Big Ω = melhor caso

Isso está incorreto.

As notações descrevem funções matemáticas.

Pior caso e melhor caso descrevem cenários de execução.

São conceitos independentes.

---

# Exemplo: Busca Sequencial

## Melhor Caso

O elemento está na primeira posição.

$$
T(n)=1
$$

Portanto:

$$
T(n)=\Theta(1)
$$

---

## Pior Caso

O elemento está na última posição ou não existe.

$$
T(n)=n
$$

Portanto:

$$
T(n)=\Theta(n)
$$

---

# Exercícios

## Questão 1

Mostre que:

$$
7n+12
=====

O(n)
$$

---

## Questão 2

Mostre que:

$$
n^3+2n
======

\Theta(n^3)
$$

---

## Questão 3

Determine qual cresce mais rapidamente:

$$
n\log n
$$

ou

$$
n^{1.5}
$$

---

## Questão 4

Ordene por crescimento:

$$
n
$$

$$
\log n
$$

$$
n^2
$$

$$
n!
$$

$$
2^n
$$
