# Introdução à Análise e Projeto de Algoritmos

> Material consolidado e expandido a partir das aulas de Introdução a Algoritmos e Análise de Algoritmos.

---

# O que é um Algoritmo?

Um algoritmo é uma sequência finita de instruções não ambíguas capaz de transformar uma entrada em uma saída desejada.

## Exemplo

Entrada:

```text
[31, 41, 59, 26, 58]
```

Saída:

```text
[26, 31, 41, 58, 59]
```

O algoritmo de ordenação define exatamente quais passos devem ser executados para transformar a entrada na saída.

## Características Fundamentais

### Entrada

Possui zero ou mais entradas.

### Saída

Possui pelo menos uma saída.

### Precisão

Cada passo deve ser claramente definido.

### Finitude

O algoritmo deve terminar após um número finito de etapas.

### Efetividade

Cada operação deve ser executável utilizando recursos computacionais reais.

---

# Instância de um Problema

Uma instância é uma entrada específica para um problema.

Exemplo:

Problema:

> Encontrar um número em um vetor.

Instância:

```text
Vetor: [2, 4, 5, 7, 10]
Buscar: 7
```

---

# Corretude

Um algoritmo é correto quando produz a saída correta para qualquer entrada válida.

## Exemplo

Um algoritmo de ordenação é correto se para qualquer vetor:

```text
[5, 2, 8, 1]
```

ele produzir:

```text
[1, 2, 5, 8]
```

---

# Computabilidade

Nem todo problema possui solução algorítmica.

## Tese de Church-Turing

> Toda função computável pode ser computada por uma Máquina de Turing.

## Máquina de Turing

Modelo teórico composto por:

- Fita infinita.
- Cabeça de leitura/escrita.
- Conjunto finito de estados.
- Função de transição.

### Possíveis Resultados

1. Aceita a entrada.
2. Rejeita a entrada.
3. Entra em loop infinito.

---

# Algoritmo vs Programa

| Algoritmo                 | Programa                |
|---------------------------|-------------------------|
| Solução abstrata          | Implementação           |
| Independente de linguagem | Dependente de linguagem |
| Projeto                   | Código executável       |
| Análise                   | Testes                  |

---

# Eficácia e Eficiência

## Eficácia

Capacidade de resolver corretamente o problema.

## Eficiência

Capacidade de resolver o problema utilizando poucos recursos.

Recursos comuns:

- Tempo de CPU
- Memória
- I/O
- Rede
- Energia

Um algoritmo pode ser eficaz e pouco eficiente.

---

# Busca Sequencial

## Ideia

Percorrer todos os elementos até encontrar o desejado.

### Implementação em Go

```go
func LinearSearch(v []int, target int) int {
    for i, value := range v {
        if value == target {
            return i
        }
    }
    return -1
}
```

## Exemplo

```text
[2, 4, 5, 7, 10, 12, 18, 20, 21, 22, 28]
```

Buscando 20.

Comparações:

```text
2
4
5
7
10
12
18
20
```

Encontrado após 8 comparações.

## Complexidade

Melhor caso:

$$
\Theta(1)
$$

Pior caso:

$$
\Theta(n)
$$

---

# Busca Binária

A busca binária exige que o vetor esteja ordenado.

## Ideia

A cada passo metade dos elementos é descartada.

## Implementação em Go

```go
func BinarySearch(v []int, target int) int {
    left := 0
    right := len(v)-1

    for left <= right {
        mid := (left + right) / 2

        if v[mid] == target {
            return mid
        }

        if v[mid] < target {
            left = mid + 1
        } else {
            right = mid - 1
        }
    }

    return -1
}
```

## Exemplo

Vetor:

```text
[2,4,5,7,10,12,18,20,21,22,28]
```

### Iteração 1

$$
m = \frac{0+10}{2}=5
$$

Valor encontrado:

```text
12
```

Como:

$$
12 < 20
$$

Descartamos a metade esquerda.

### Iteração 2

$$
m = \frac{6+10}{2}=8
$$

Valor:

```text
21
```

Como:

$$
21 > 20
$$

Descartamos a metade direita.

### Iteração 3

$$
m = \frac{6+7}{2}=6
$$

Valor:

```text
18
```

### Iteração 4

Elemento encontrado.

## Complexidade

Melhor caso:

$$
\Theta(1)
$$

Pior caso:

$$
\Theta(\log n)
$$

---

# Como Analisar Algoritmos

## Abordagem Empírica

Executa o algoritmo e mede o tempo.

### Vantagens

- Fácil de compreender.
- Reflete o ambiente real.

### Desvantagens

- Depende do hardware.
- Depende da linguagem.
- Depende das entradas.

## Abordagem Matemática

Analisa o algoritmo sem executá-lo.

### Vantagens

- Independente de hardware.
- Independente de linguagem.

### Desvantagens

- Aproximação teórica.

---

# Modelo RAM

A análise clássica assume o modelo RAM (Random Access Machine).

Hipóteses:

- Um único processador.
- Instruções executadas sequencialmente.
- Cada operação elementar custa tempo constante.

Exemplos:

```text
Soma
Subtração
Comparação
Atribuição
```

Todas possuem custo constante.

---

# Contagem de Instruções

## Exemplo

```go
sum := 0

for i := 0; i < n; i++ {
    sum += values[i]
}
```

Custos:

```text
Inicialização      -> 1
Comparação         -> n + 1
Incremento         -> n
Soma               -> n
```

Função custo:

$$
f(n)=3n+2
$$

---

# Análise Assintótica

Estuda o comportamento quando:

$$
n \rightarrow \infty
$$

Ignoramos:

- Constantes
- Termos menos significativos

Exemplo:

$$
f(n)=10n^2+100
$$

O termo dominante é:

$$
n^2
$$

Logo:

$$
\Theta(n^2)
$$

---

# Por Que a Busca Binária é Logarítmica?

A cada iteração:

$$
n
$$

torna-se:

$$
\frac{n}{2}
$$

Depois:

$$
\frac{n}{4}
$$

Depois:

$$
\frac{n}{8}
$$

Generalizando:

$$
\frac{n}{2^k}
$$

Quando resta apenas um elemento:

$$
\frac{n}{2^k}=1
$$

Logo:

$$
n=2^k
$$

Aplicando logaritmo:

$$
k=\log_2 n
$$

Portanto:

$$
T(n)=\Theta(\log n)
$$

---

# Classes de Complexidade

## Constante

$$
\Theta(1)
$$

## Logarítmica

$$
\Theta(\log n)
$$

## Linear

$$
\Theta(n)
$$

## Linearítmica

$$
\Theta(n\log n)
$$

## Quadrática

$$
\Theta(n^2)
$$

## Cúbica

$$
\Theta(n^3)
$$

## Exponencial

$$
\Theta(2^n)
$$

## Fatorial

$$
\Theta(n!)
$$

## Ordem de Crescimento

```text
1 < log(n) < n < nlog(n) < n² < n³ < 2ⁿ < n!
```
