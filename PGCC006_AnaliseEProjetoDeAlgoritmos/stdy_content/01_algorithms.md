# Introdução a Algoritmos e Análise de Eficiência

> O que caracteriza um algoritmo, corretude, computabilidade, buscas sequencial e binária,
> o modelo RAM e os primeiros passos da análise de eficiência.

## O que é um algoritmo?

Um **algoritmo** é uma sequência finita de instruções não ambíguas capaz de transformar
uma entrada em uma saída desejada. Por exemplo, um algoritmo de ordenação recebe
`[31, 41, 59, 26, 58]` e produz `[26, 31, 41, 58, 59]`, definindo exatamente quais
passos executar para chegar da entrada à saída.

Cinco características são fundamentais:

| Característica | Significado |
|----------------|-------------|
| **Entrada**    | Possui zero ou mais entradas |
| **Saída**      | Possui pelo menos uma saída |
| **Precisão**   | Cada passo é claramente definido, sem ambiguidade |
| **Finitude**   | Termina após um número finito de etapas |
| **Efetividade**| Cada operação é executável com recursos computacionais reais |

Uma **instância** de um problema é uma entrada específica dele. Para o problema
"encontrar um número em um vetor", uma instância é: vetor `[2, 4, 5, 7, 10]`,
buscar `7`. Um algoritmo é **correto** quando produz a saída certa para *toda*
instância válida do problema - não basta funcionar para alguns casos: a corretude
é uma afirmação universal sobre o conjunto de entradas.

## Computabilidade

Nem todo problema possui solução algorítmica. A **Tese de Church-Turing** afirma que
toda função computável pode ser computada por uma **Máquina de Turing** - o modelo
teórico composto por uma fita infinita, uma cabeça de leitura/escrita, um conjunto
finito de estados e uma função de transição. Diante de uma entrada, uma Máquina de
Turing pode aceitá-la, rejeitá-la ou entrar em *loop* infinito - e é justamente a
impossibilidade de decidir, em geral, se ela para (o **problema da parada**) que
mostra a existência de problemas sem solução algorítmica.

## Algoritmo × programa

| Algoritmo                 | Programa                |
|---------------------------|-------------------------|
| Solução abstrata          | Implementação           |
| Independente de linguagem | Dependente de linguagem |
| Objeto de projeto         | Código executável       |
| Objeto de análise         | Objeto de testes        |

**Eficácia** é a capacidade de resolver corretamente o problema; **eficiência** é
resolvê-lo usando poucos recursos - tempo de CPU, memória, I/O, rede, energia.
Um algoritmo pode ser eficaz e ainda assim pouco eficiente; a análise de algoritmos
existe para comparar soluções eficazes pelo seu custo.

Provar formalmente que um algoritmo é correto para *toda* entrada válida exige uma
técnica de prova - a mais usada para algoritmos iterativos é o **invariante de
laço**, aplicada em detalhe às buscas sequencial e binária em
[`05_corretude.md`](05_corretude.md).

## Busca sequencial

Percorre todos os elementos até encontrar o alvo:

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

Buscando `20` em `[2, 4, 5, 7, 10, 12, 18, 20, 21, 22, 28]`, o algoritmo compara
`2, 4, 5, 7, 10, 12, 18, 20` - encontra após 8 comparações.

O custo depende de *onde* o alvo está: no melhor caso (primeira posição) faz 1
comparação, custo $\Theta(1)$; no pior caso (última posição ou ausente) percorre o
vetor inteiro, custo $\Theta(n)$; no caso médio, com o alvo presente em posição
uniformemente aleatória, faz cerca de $n/2$ comparações - ainda $\Theta(n)$.

## Busca binária

Exige o vetor **ordenado**: a cada passo, compara o alvo com o elemento central e
descarta metade dos elementos restantes.

```go
func BinarySearch(v []int, target int) int {
    left := 0
    right := len(v) - 1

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

Traço da busca por `20` em `[2, 4, 5, 7, 10, 12, 18, 20, 21, 22, 28]` (índices 0-10):

| Iteração | `left` | `right` | `mid` | `v[mid]` | Ação |
|----------|--------|---------|-------|----------|------|
| 1 | 0 | 10 | 5 | 12 | $12 < 20$: descarta metade esquerda |
| 2 | 6 | 10 | 8 | 21 | $21 > 20$: descarta metade direita |
| 3 | 6 | 7  | 6 | 18 | $18 < 20$: avança à direita |
| 4 | 7 | 7  | 7 | 20 | encontrado |

Melhor caso $\Theta(1)$ (alvo no centro), pior caso $\Theta(\log n)$. Com um vetor
de um milhão de elementos, o pior caso da busca sequencial faz $10^6$ comparações;
a busca binária faz cerca de $\log_2 10^6 \approx 20$.

### Por que a busca binária é logarítmica?

A cada iteração o tamanho do espaço de busca cai pela metade: de $n$ para $n/2$,
depois $n/4$, $n/8$, e após $k$ iterações resta $n/2^k$. O laço termina quando
sobra um único elemento:

$$
\begin{aligned}
\frac{n}{2^k} = 1 \;\Longrightarrow\; n &= 2^k \\
\log_2 n &= k
\end{aligned}
$$

Logo o número de iterações é $k = \log_2 n$ e $T(n) = \Theta(\log n)$.

## Como analisar algoritmos

Há duas abordagens complementares:

| | Abordagem empírica | Abordagem matemática |
|---|---|---|
| **Como** | Executa o algoritmo e mede tempo/memória | Analisa o algoritmo sem executá-lo |
| **Vantagens** | Fácil de compreender; reflete o ambiente real | Independente de hardware, linguagem e carga da máquina |
| **Desvantagens** | Depende do hardware, da linguagem e das entradas escolhidas | É uma aproximação teórica |

Na prática, a análise matemática orienta o projeto (qual algoritmo escolher) e a
medição empírica valida a implementação (constantes, cache, custos reais).

## Modelo RAM

A análise clássica assume o modelo **RAM** (*Random Access Machine*):

- um único processador, com instruções executadas sequencialmente;
- acesso a qualquer posição de memória em tempo constante;
- cada operação elementar - soma, subtração, comparação, atribuição, acesso
  indexado - custa tempo constante.

O modelo abstrai detalhes reais (hierarquia de cache, paralelismo, pipeline), mas é
o que permite comparar algoritmos de forma independente da máquina: contamos
*operações*, não segundos.

## Contagem de instruções

Para o laço de soma:

```go
sum := 0

for i := 0; i < n; i++ {
    sum += values[i]
}
```

contamos cada operação elementar em função de $n$:

| Operação | Vezes executada |
|----------|-----------------|
| Inicialização (`sum := 0`, `i := 0`) | $1$ |
| Comparação `i < n` | $n + 1$ |
| Incremento `i++` | $n$ |
| Soma `sum += values[i]` | $n$ |

O custo total é a função:

$$f(n) = 3n + 2$$

## Análise assintótica

A análise assintótica estuda o comportamento do custo quando $n \to \infty$,
ignorando constantes multiplicativas e termos menos significativos - o que importa
é o **termo dominante**. Para $f(n) = 10n^2 + 100$, o termo dominante é $n^2$ e,
portanto, $f(n) = \Theta(n^2)$. A justificativa prática: para $n$ grande, o termo
dominante responde por praticamente todo o custo, e constantes dependem de detalhes
de máquina que o modelo RAM deliberadamente abstrai.

Um exemplo clássico ilustra por que a análise assintótica ignora valores pequenos
de $n$: comparando $f(n) = n + 10$ e $g(n) = 100n$, para $n$ pequeno $f$ parece bem
menor que $g$; mas ambas crescem linearmente, e para $n$ suficientemente grande a
razão $g(n)/f(n)$ tende a $100$ - uma constante. As duas funções pertencem à mesma
**ordem de complexidade**, $\Theta(n)$, e a matemática que se interessa apenas por
esse comportamento para valores enormes de $n$ é chamada, por isso, de *assintótica*.

As notações formais que comparam funções de custo - Big $O$, Big $\Omega$ e Big
$\Theta$, com suas definições por constantes $c$ e $n_0$ - são desenvolvidas em
[`03_analise_assintotica.md`](03_analise_assintotica.md).

## Classes de complexidade

As classes mais comuns, com um algoritmo típico de cada uma e o tempo aproximado
para $n = 10^6$ em uma máquina de $10^8$ operações por segundo:

| Classe | Nome | Exemplo típico | Tempo para $n = 10^6$ |
|--------|------|----------------|------------------------|
| $\Theta(1)$        | Constante    | Acesso a posição de vetor, tabela hash | instantâneo |
| $\Theta(\log n)$   | Logarítmica  | Busca binária                          | $\approx 20$ operações |
| $\Theta(n)$        | Linear       | Busca sequencial, soma de vetor        | $\approx 0{,}01$ s |
| $\Theta(n \log n)$ | Linearítmica | Mergesort, heapsort                    | $\approx 0{,}2$ s |
| $\Theta(n^2)$      | Quadrática   | Bubble sort, selection sort            | $\approx 2{,}8$ h |
| $\Theta(n^3)$      | Cúbica       | Multiplicação ingênua de matrizes ($n \times n$) | inviável |
| $\Theta(2^n)$      | Exponencial  | Enumerar todos os subconjuntos         | inviável já para $n \approx 50$ |
| $\Theta(n!)$       | Fatorial     | Enumerar todas as permutações          | inviável já para $n \approx 20$ |

A ordem de crescimento é:

$$1 < \log n < \sqrt{n} < n < n \log n < n^2 < n^3 < 2^n < n!$$

Duas consequências práticas: (1) entre classes diferentes, nenhuma constante salva a
classe pior - um $\Theta(n \log n)$ com constante alta vence um $\Theta(n^2)$ com
constante baixa a partir de algum $n$; (2) dentro da mesma classe, constantes e
termos menores voltam a importar, e aí a medição empírica decide.

Um erro comum é confundir "pior caso" e "melhor caso" com as notações $O$ e
$\Omega$ - são conceitos ortogonais: as notações descrevem limites de uma
**função de custo**, e o caso (melhor, médio ou pior) descreve **qual entrada**
gerou essa função. As definições formais de $O$, $\Omega$, $\Theta$, suas
propriedades algébricas e essa distinção entre casos e notações são desenvolvidas
com rigor em [`03_analise_assintotica.md`](03_analise_assintotica.md).
