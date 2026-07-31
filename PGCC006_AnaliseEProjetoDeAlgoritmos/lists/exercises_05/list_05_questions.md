# Lista de Exercícios 05

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

---

## Questão 01

Explique a diferença entre um algoritmo *in place* e *not in place*. Exemplifique um algoritmo para cada um dos casos.

---

## Questão 02

Em quais situações você optaria por desenvolver um algoritmo utilizando a estratégia Força Bruta?

---

## Questão 03

Explique passo-a-passo como o algoritmo BubbleSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

---

## Questão 04

Explique passo-a-passo como o algoritmo SelectionSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

---

## Questão 05

Analise a complexidade do BubbleSort e do SelectionSort para os seguintes casos:

a. Vetor com números aleatórios

b. Vetor ordenado de forma ascendente

c. Vetor ordenado de forma descendente

---

## Questão 06

Uma topologia de rede especifica como computadores, impressoras e outros dispositivos estão conectados em uma rede. A
figura abaixo ilustra três topologias de redes: anel, estrela e malha totalmente conectada. Você recebe uma matriz
booleana $A[0..n-1, 0..n-1]$, onde $n > 3$, que é a matriz de adjacência de um grafo modelando uma rede com uma dessas
topologias. Projete um algoritmo de força bruta para determinar qual a topologia da rede.

**ring**

```mermaid
graph LR
    R1((1)) --- R2((2))
    R2 --- R3((3))
    R3 --- R4((4))
    R4 --- R5((5))
    R5 --- R6((6))
    R6 --- R1
```

**star**

```mermaid
graph LR
    S1((1)) --- S2((2))
    S1 --- S3((3))
    S1 --- S4((4))
    S1 --- S5((5))
    S1 --- S6((6))
```

**fully connected mesh**

```mermaid
graph LR
    M1((1)) --- M2((2))
    M1 --- M3((3))
    M1 --- M4((4))
    M1 --- M5((5))
    M1 --- M6((6))
    M2 --- M3
    M2 --- M4
    M2 --- M5
    M2 --- M6
    M3 --- M4
    M3 --- M5
    M3 --- M6
    M4 --- M5
    M4 --- M6
    M5 --- M6
```

---

## Questão 07

Considere o problema de contar, em um determinado texto, o número de substrings que começam com um A e terminam com um
B. Por exemplo, existem quatro desses substrings em `CABAAXBYA`. Projete um algoritmo de força bruta para esta tarefa.

---

## Questão 08

Explique passo-a-passo como o algoritmo Lomuto partition funciona. Ilustre o seu funcionamento a partir de um exemplo.

---

## Questão 09

Explique passo-a-passo como o algoritmo QuickSelect funciona. Ilustre o seu funcionamento a partir de um exemplo.

---

## Questão 10

Explique passo-a-passo como o algoritmo MergeSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

---

## Questão 11

Explique passo-a-passo como o algoritmo QuickSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

---

## Questão 12

Analise a complexidade do MergeSort e do QuickSort para os seguintes casos:

a. Vetor com números aleatórios

b. Vetor ordenado de forma ascendente

c. Vetor ordenado de forma descendente

---

## Questão 13

Explique o que é uma heap. Dê um exemplo.

---

## Questão 14

Explique passo-a-passo como o algoritmo HeapSort funciona. Ilustre o seu funcionamento a partir de um exemplo.

---

## Questão 15

Analise a complexidade do HeapSort para os seguintes casos:

a. Vetor com números aleatórios

b. Vetor ordenado de forma ascendente

c. Vetor ordenado de forma descendente

---

## Questão 16

Considere o problema de encontrar a distância entre os dois números mais próximos em um vetor de **n** números. A
distância entre dois números $x$ e $y$ é calculado como $|x - y|$.

a. Projete um algoritmo baseado em força bruta para resolver este problema.

b. Projete um algoritmo baseado em pré-ordenação para resolver este problema.

c. Compare a eficiência dos algoritmos.
