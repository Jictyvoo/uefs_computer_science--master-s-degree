# Recorrências

> Como analisar algoritmos recursivos: o que é uma recorrência, como montá-la a partir do código e como resolvê-la por expansão/substituição, árvore de recursão e Teorema Mestre, com exemplos completos e prova por indução.

## Análise de algoritmos recursivos

A análise de algoritmos recursivos envolve a solução de **recorrências**. Uma recorrência é uma expressão que dá o valor de uma função em termos dos valores anteriores da mesma função. Por exemplo:

$$F(n) = F(n-1) + 3n + 2$$

Aqui o valor de $F(n)$ é calculado em termos de $F(n-1)$: para saber o custo da entrada de tamanho $n$, precisamos do custo da entrada de tamanho $n-1$, e assim por diante até um caso base.

*Diagrama: chamadas recursivas de `factorial(n)` para $n = 3$ - cada chamada `return n * factorial(n - 1)` dispara uma nova chamada com $n = 2$, depois $n = 1$, quando `if (n <= 1) return 1` encerra a recursão e os resultados retornam empilhados.*

**Resolver uma recorrência** significa encontrar uma **fórmula fechada** que dê o valor diretamente em termos de seus parâmetros - geralmente uma combinação de polinômios, quocientes de polinômios, logaritmos, exponenciais etc. Com a fórmula fechada em mãos, a classe de complexidade ($\Theta$) sai imediatamente.

---

## Montando uma recorrência: impressão recursiva

Considere o algoritmo que imprime o valor de $n$, decrementando-o de maneira recursiva:

```text
Algorithm 1: Test(n)
1  if n > 0 then
2      print(n);
3      Test(n-1);
4  end
```

Queremos uma função de complexidade de tempo $T(n)$, onde $n$ é o número de vezes que o valor será impresso. O custo das linhas 1 e 2 é $\Theta(1)$. E o custo da linha 3? É exatamente $T(n-1)$: o tempo de resolver o mesmo problema com entrada uma unidade menor.

Contando as operações do corpo - uma comparação, uma impressão e uma subtração - temos 3 operações mais o tempo de execução para uma entrada de tamanho $n-1$:

$$T(n) = T(n-1) + 3$$

Para $n = 0$ (caso base, só executa a comparação), $T(0) = 1$.

**Expandindo a recorrência** (método da substituição/expansão):

$$
\begin{aligned}
T(n) &= T(n-1) + 3 \\
T(n) &= (T(n-2) + 3) + 3 \\
T(n) &= ((T(n-3) + 3) + 3) + 3
\end{aligned}
$$

De forma geral, após $k$ expansões:

$$T(n) = T(n-k) + 3k$$

Quando termina o algoritmo? Quando $n - k = 0$ - neste momento é alcançado o caso base, onde $T(0) = 1$. De $n - k = 0$ vem $k = n$; substituindo na forma geral:

$$
\begin{aligned}
T(n) &= T(n-k) + 3k \\
     &= T(n-n) + 3n \\
     &= T(0) + 3n \\
     &= 1 + 3n
\end{aligned}
$$

Logo, a complexidade de tempo do algoritmo é $\Theta(n)$.

---

## Montando uma recorrência: exponenciação recursiva

Agora a função que calcula $a^n$ de maneira recursiva:

```text
Algorithm 2:
1  function int exp(int a, int n)
2      if n == 1 then
3          return a;
4      else
5          return a * exp(a, n-1);
6      end
7  end
```

Queremos $T(n)$, onde $n$ é o expoente e indica o número de vezes que temos que multiplicar a base. O custo das linhas 2 e 3 é $\Theta(1)$; o custo da linha 5 é $T(n-1)$ mais as operações locais.

No algoritmo temos uma comparação, uma multiplicação, uma subtração e um retorno - 4 operações mais o tempo de execução para uma entrada de tamanho $n-1$:

$$T(n) = T(n-1) + 4$$

Para $n = 1$ (caso base: comparação + retorno), $T(1) = 2$.

**Expandindo:**

$$
\begin{aligned}
T(n) &= T(n-1) + 4 \\
T(n) &= (T(n-2) + 4) + 4 \\
T(n) &= ((T(n-3) + 4) + 4) + 4
\end{aligned}
$$

De forma geral, $T(n) = T(n-k) + 4k$. O algoritmo termina quando $n - k = 1$ - o caso base $T(1) = 2$ é alcançado. De $n - k = 1$ vem $k = n - 1$; substituindo:

$$
\begin{aligned}
T(n) &= T(n-k) + 4k \\
     &= T(n-(n-1)) + 4(n-1) \\
     &= T(1) + 4n - 4 \\
     &= 2 + 4n - 4 \\
     &= 4n - 2
\end{aligned}
$$

Logo, a complexidade de tempo do algoritmo é $\Theta(n)$.

---

## Relação de recorrência e métodos de resolução

Uma **relação de recorrência** é uma equação que descreve uma função em termos de si mesma. Para estimar o tempo de algoritmos recursivos que reduzem a entrada em uma unidade, usamos a forma geral:

$$T(n) = \begin{cases} \Theta(1) & \text{se } n = 1 \\ T(n-1) + f(n) & \text{se } n > 1 \end{cases}$$

Três métodos clássicos para resolver recorrências:

| Método | Ideia | Observação |
|---|---|---|
| **Árvore de recursão** | Converte a recorrência em uma árvore cujos nós representam os custos envolvidos em cada nível da recursão | Serve principalmente para ter uma *intuição* do problema |
| **Substituição** | Substituições sucessivas (expansão) até identificar um padrão, depois fechar a fórmula no caso base | O palpite pode ser confirmado por indução |
| **Teorema Mestre** | Solução pronta para todas as recorrências do tipo $T(n) = aT(n/b) + f(n)$ | Típico de algoritmos *divide and conquer* |

### Árvore de recursão

Para `Test(3)` (Algoritmo 1), a árvore de recursão é uma cadeia - cada chamada faz um `if`, um `print` e dispara uma única chamada menor:

```text
Test(3)
├── if e print(3)
└── Test(2)
    ├── if e print(2)
    └── Test(1)
        ├── if e print(1)
        └── Test(0)
            └── if        (caso base: só a comparação)
```

Para $n$ chamadas: o `if` é executado $n + 1$ vezes (no exemplo, $3+1$ vezes) e o `print` é executado $n$ vezes (no exemplo, 3 vezes). Somando os custos de todos os nós:

$$f(n) = n + 1 + n = 2n + 1$$

Portanto $\Theta(n)$, confirmando o resultado obtido por expansão.

---

## Método da substituição: busca sequencial

O custo de buscar 1 elemento em um arranjo é o custo de verificar se um elemento é igual ao elemento procurado ($c$) mais o custo de buscar nos elementos subsequentes ($T(n-1)$).

*Figura: arranjo de 11 posições (índices 0 a 10) com os valores 2, 4, 5, 7, 10, 12, 18, 20, 21, 22, 28 - a primeira posição custa $c$ (comparação) e o restante do arranjo custa $T(n-1)$.*

$$T(n) = \begin{cases} c & \text{se } n = 1 \\ T(n-1) + c & \text{se } n > 1 \end{cases}$$

**Substituições sucessivas.** Partindo de $T(n) = T(n-1) + c$ (Equação 1):

$$
\begin{aligned}
T(n-1) &= T((n-1)-1) + c = T(n-2) + c \\
T(n) &= T(n-2) + c + c = T(n-2) + 2c \quad (2) \\
T(n-2) &= T((n-2)-1) + c = T(n-3) + c \\
T(n) &= T(n-3) + c + 2c = T(n-3) + 3c \quad (3) \\
T(n-3) &= T((n-3)-1) + c = T(n-4) + c \\
T(n) &= T(n-4) + c + 3c = T(n-4) + 4c \quad (4)
\end{aligned}
$$

E se continuarmos $k$ vezes? O padrão identificado é:

$$T(n) = T(n-k) + kc$$

**Quando o algoritmo para?** Quando $n - k = 1$, ou seja, $k = n - 1$. Substituindo na função encontrada:

$$
\begin{aligned}
T(n) &= T(n-k) + kc \\
     &= T(n-(n-1)) + (n-1)c \\
     &= T(n-n+1) + nc - c \\
     &= T(1) + nc - c \\
     &= c + nc - c \\
     &= nc
\end{aligned}
$$

Logo, a complexidade de tempo do algoritmo é $\Theta(n)$.

### Prova por indução

O método da substituição sugere $T(n) = nc$; a indução confirma:

- **Caso base** ($n = 1$): $T(1) = 1c = c$. Verdade, pois é exatamente o caso base da recorrência.
- **Hipótese da indução**: $T(n) = nc$ é verdade para qualquer $n > 1$ (em particular, vale para $n-1$: $T(n-1) = (n-1)c$).
- **Passo da indução**:

$$
\begin{aligned}
T(n) &= T(n-1) + c \\
     &= (n-1)c + c \\
     &= nc - c + c \\
     &= nc
\end{aligned}
$$

Como queríamos demonstrar.

---

## Teorema Mestre

O Teorema Mestre pode ser aplicado a recorrências do tipo

$$T(n) = aT(n/b) + f(n)$$

onde $a \ge 1$, $b > 1$ e $f(n)$ é uma função assintoticamente positiva. Intuitivamente: $a$ é o número de subproblemas, $n/b$ o tamanho de cada subproblema e $f(n)$ o custo de dividir e combinar. O método compara $f(n)$ com $n^{\log_b a}$ e exige memorizar três casos:

1. Se $f(n) \in O(n^{\log_b a - \varepsilon})$ para alguma constante $\varepsilon > 0$, então $T(n) \in \Theta(n^{\log_b a})$.
2. Se $f(n) \in \Theta(n^{\log_b a})$, então $T(n) \in \Theta(n^{\log_b a} \log n)$.
3. Se $f(n) \in \Omega(n^{\log_b a + \varepsilon})$ para alguma constante $\varepsilon > 0$ **e** se $a f(n/b) \le c f(n)$ para alguma constante $c < 1$ e para todo $n$ suficientemente grande (condição de regularidade), então $T(n) \in \Theta(f(n))$.

Ou seja: se $f(n)$ é polinomialmente *menor* que $n^{\log_b a}$, o custo das folhas domina (caso 1); se é *igual*, os níveis se equilibram e ganha um fator $\log n$ (caso 2); se é polinomialmente *maior* e regular, a raiz domina (caso 3). Nos exemplos a seguir, $\log$ sem base indica base 2.

### Exemplo 1: T(n) = 9T(n/3) + n

Identificando: $a = 9$, $b = 3$, $f(n) = n$, e $n^{\log_b a} = n^{\log_3 9} = n^2$. Qual caso se aplica?

**Testando o 1º caso**, $f(n) \in O(n^{\log_b a - \varepsilon})$:

$$
\begin{aligned}
n &\in O(n^{\log_3 9 - \varepsilon}) \\
n &\in O(n^{2-\varepsilon}) \\
n &\le c\,n^{2-\varepsilon} \quad \text{com } \varepsilon = 1 \\
n &\le c\,n^{1} \quad \text{com } c = 1
\end{aligned}
$$

Verdade! Aplicando o teorema (caso 1):

$$T(n) \in \Theta(n^{\log_3 9}) = \Theta(n^2)$$

### Exemplo 2: T(n) = 2T(n/4) + √n

Identificando: $a = 2$, $b = 4$, $f(n) = \sqrt{n}$, e $n^{\log_b a} = n^{\log_4 2} = n^{0.5}$. Qual caso se aplica?

**Testando o 1º caso**, $f(n) \in O(n^{\log_4 2 - \varepsilon})$:

$$
\begin{aligned}
\sqrt{n} &\in O(n^{0.5-\varepsilon}) \\
\sqrt{n} &\le c\,n^{0.5-\varepsilon} \quad \text{com } \varepsilon = 0.1 \\
\sqrt{n} &\le c\,n^{0.4} \\
n^{0.5} &\le c\,n^{0.4}
\end{aligned}
$$

Falso! $n^{0.5}$ cresce mais rápido que $n^{0.4}$, então nenhuma constante $c$ segura a desigualdade para todo $n$ grande.

**Testando o 2º caso**, $f(n) \in \Theta(n^{\log_4 2})$:

$$
\begin{aligned}
\sqrt{n} &\in \Theta(n^{\log_4 2}) \\
\sqrt{n} &\in \Theta(n^{0.5}) \\
c_1 n^{0.5} \le \sqrt{n} &\le c_2\,n^{0.5} \\
c_1 n^{0.5} \le n^{0.5} &\le c_2\,n^{0.5} \quad \text{com } c_1 = c_2 = 1 \\
n^{0.5} \le n^{0.5} &\le n^{0.5}
\end{aligned}
$$

Verdade! Aplicando o teorema (caso 2):

$$T(n) \in \Theta(n^{\log_4 2} \log n) = \Theta(n^{0.5} \log n) = \Theta(\sqrt{n}\,\log n)$$

### Exemplo 3: T(n) = 3T(n/4) + n·log n

Identificando: $a = 3$, $b = 4$, $f(n) = n \log n$, e $n^{\log_b a} = n^{\log_4 3} \approx n^{0.79}$. Qual caso se aplica?

**Testando o 1º caso**, $f(n) \in O(n^{\log_4 3 - \varepsilon})$:

$$
\begin{aligned}
n \log n &\in O(n^{\log_4 3 - \varepsilon}) \\
n \log n &\in O(n^{0.79-\varepsilon}) \\
n \log n &\le c\,n^{0.79-\varepsilon} \quad \text{com } \varepsilon = 0.01 \\
n \log n &\le c\,n^{0.78}
\end{aligned}
$$

Falso! $n \log n$ é assintoticamente maior que qualquer $n^{0.78}$.

**Testando o 2º caso**, $f(n) \in \Theta(n^{\log_4 3})$:

$$
\begin{aligned}
n \log n &\in \Theta(n^{0.79}) \\
c_1 n^{0.79} \le n \log n &\le c_2\,n^{0.79}
\end{aligned}
$$

A primeira desigualdade, $c_1 n^{0.79} \le n \log n$, é verdade; mas a segunda, $n \log n \le c_2\,n^{0.79}$, é falsa. Logo o 2º caso não se aplica.

**Testando o 3º caso**, $f(n) \in \Omega(n^{\log_4 3 + \varepsilon})$:

$$
\begin{aligned}
n \log n &\in \Omega(n^{0.79+\varepsilon}) \\
n \log n &\ge c\,n^{0.79+\varepsilon} \quad \text{com } \varepsilon = 0.21 \\
n \log n &\ge c\,n^{0.79+0.21} \\
n \log n &\ge c\,n^{1} \\
\log n &\ge c
\end{aligned}
$$

Verdade! Falta verificar a **condição de regularidade** $a f(n/b) \le c f(n)$ para algum $c < 1$:

$$
\begin{aligned}
3 f(n/4) &\le c\,f(n) \\
3\,\frac{n}{4} \log\frac{n}{4} &\le c\,n \log n \\
3\,\frac{n}{4} (\log n - \log 4) &\le c\,n \log n \\
3\,\frac{n}{4} (\log n - 2) &\le c\,n \log n \quad \text{com } c = \frac{3}{4} \\
\frac{3n}{4} \log n - \frac{3n}{4} \cdot 2 &\le \frac{3n}{4} \log n \\
\log n - 2 &\le \log n
\end{aligned}
$$

Verdade! Aplicando o teorema (caso 3):

$$T(n) \in \Theta(f(n)) = \Theta(n \log n)$$

### Resumo dos exemplos

| Recorrência | $a$ | $b$ | $f(n)$ | $n^{\log_b a}$ | Caso | Resultado |
|---|---|---|---|---|---|---|
| $T(n) = 9T(n/3) + n$ | 9 | 3 | $n$ | $n^2$ | 1º | $\Theta(n^2)$ |
| $T(n) = 2T(n/4) + \sqrt{n}$ | 2 | 4 | $\sqrt{n}$ | $n^{0.5}$ | 2º | $\Theta(\sqrt{n}\,\log n)$ |
| $T(n) = 3T(n/4) + n \log n$ | 3 | 4 | $n \log n$ | $n^{0.79}$ | 3º | $\Theta(n \log n)$ |

---

## Referências

- CORMEN, T. H.; LEISERSON, C. E.; RIVEST, R. L.; STEIN, C. **Algoritmos**. 3ª edição, Elsevier, 2012.

*Material elaborado pelo Prof. Matheus Giovanni Pires (UEFS), com agradecimentos aos professores Ana Lúcia Marreiros Maia e João Rocha Jr. pela disponibilização de seus materiais.*
