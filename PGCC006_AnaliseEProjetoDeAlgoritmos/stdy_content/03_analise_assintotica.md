# Análise Assintótica

> Formaliza a comparação assintótica de funções de custo: dominação assintótica, as notações $O$, $\Omega$ e $\Theta$ com suas definições por constantes $c$ e $n_0$, operações com Big O, a hierarquia de crescimento das funções mais comuns e os cuidados para não confundir pior/melhor caso com as notações.

## Comportamento assintótico

Sejam $f(n) \ge 0$ e $g(n) \ge 0$ duas funções.

**Definição (dominação assintótica):** $f(n)$ **domina assintoticamente** $g(n)$ se existem duas constantes positivas $c$ e $n_0$ tais que, para $n \ge n_0$:

$$g(n) \le c \cdot f(n)$$

*Figura: gráfico de $f(n)$ e $g(n)$ em função de $n$; a partir de um ponto $n_0$ marcado no eixo, a curva de $f(n)$ (multiplicada por $c$) fica sempre acima de $g(n)$.*

A ideia central: o que acontece antes de $n_0$ não interessa - a análise olha apenas o comportamento da função para entradas suficientemente grandes.

---

## Comparação assintótica de funções

Ao compararmos as funções $f(n) = n^2 + 10$ e $g(n) = 100n^2$, qual delas possui maior custo computacional? Qual delas possui maior complexidade?

Para valores pequenos de $n$, os valores absolutos diferem bastante:

| $n$ | $f(n) = n^2 + 10$ | $g(n) = 100n^2$ |
|----:|------------------:|----------------:|
| 1   | 11    | 100     |
| 5   | 35    | 2 500   |
| 10  | 110   | 10 000  |
| 15  | 235   | 22 500  |
| 20  | 410   | 40 000  |
| 25  | 635   | 62 500  |
| 30  | 910   | 90 000  |
| 35  | 1 235 | 122 500 |
| 40  | 1 610 | 160 000 |
| 45  | 2 035 | 202 500 |
| 50  | 2 510 | 250 000 |

Apesar da diferença numérica, **as duas funções possuem a mesma complexidade**: ambas são de ordem $n^2$. A maioria das pessoas pensa automaticamente em valores pequenos de $n$, mas a Análise de Algoritmos ignora os valores pequenos e concentra-se nos valores **enormes** de $n$.

Para valores enormes de $n$, as funções

$$f(n) = n^2, \quad f(n) = n^2 + 10, \quad f(n) = 100n^2, \quad f(n) = 9999999n^2, \quad f(n) = \frac{n^2}{1000}$$

possuem todas a mesma **taxa de crescimento** e, portanto, são todas equivalentes:

- Um algoritmo com menor taxa de crescimento em comparação a outro rodará mais rápido quando o tamanho do problema for grande.
- Em outras palavras, estas funções possuem a mesma **ordem de complexidade**.
- A matemática que se interessa apenas pelos valores enormes de $n$ é chamada **assintótica**.

Na análise assintótica as funções são classificadas em **ordens assintóticas**, e todas aquelas que são de uma mesma ordem são equivalentes.

*Figura: gráfico com as curvas de $2n^2 + 1$, $2n^2 + n + 1$, $6n^2 + 3n + 5$ e $n^2$ para $n$ de 1 a 30 - todas de ordem quadrática; os coeficientes apenas deslocam as curvas, sem mudar o formato do crescimento.*

---

## Notação Big O

A notação $O$ é utilizada para descrever um **limite superior** para a ordem de complexidade das funções. Sejam $f(n) \ge 0$ e $g(n) \ge 0$ duas funções.

**Definição:** $f(n) = O(g(n))$ se existem duas constantes positivas $c$ e $n_0$ tais que, para $n \ge n_0$:

$$f(n) \le c \cdot g(n)$$

Formas de leitura de $f(n) = O(g(n))$:

- "$f(n)$ é da ordem de no máximo $g(n)$" - formal;
- "$f(n)$ é Ó de $g(n)$" - informal;
- "$f(n)$ é igual a Ó de $g(n)$" - informal;
- "$f(n)$ pertence a Ó de $g(n)$" - formal.

Escrevemos $f(n) = O(g(n))$ ou $f(n) \in O(g(n))$ para expressar que $g(n)$ **domina assintoticamente** $f(n)$.

*Figura: curvas $c \cdot g(n)$ e $f(n)$; à direita de $n_0$, $f(n)$ fica sempre abaixo de $c \cdot g(n)$. A região $n < n_0$ está marcada como "não importa".*

### Exemplo: f(n) = 2n² + 30n + 400 e g(n) = n²

$g(n)$ domina assintoticamente $f(n)$? Observe que para todo $n$ positivo temos:

$$
\begin{aligned}
f(n) &= 2n^2 + 30n + 400 \\
f(n) &\le 2n^2 + 30n^2 + 400n^2 \\
f(n) &\le 432n^2 \\
f(n) &\le 432 \, g(n)
\end{aligned}
$$

Ou seja, $f(n) \le 432\,g(n)$ para todo $n \ge 1$ (aqui $c = 432$ e $n_0 = 1$). Portanto, $f(n) = O(g(n))$.

A tabela a seguir confirma numericamente que $f(n) \le 432\,g(n)$ desde $n = 1$:

| $n$ | $f(n)$ | $432\,g(n)$ |
|----:|-------:|------------:|
| 1  | 432 | 432    |
| 2  | 468 | 1 728  |
| 3  | 508 | 3 888  |
| 4  | 552 | 6 912  |
| 5  | 600 | 10 800 |
| 6  | 652 | 15 552 |
| 7  | 708 | 21 168 |
| 8  | 768 | 27 648 |
| 9  | 832 | 34 992 |
| 10 | 900 | 43 200 |

### Mesmo exemplo por outro caminho: c = 100

Poderíamos chegar à mesma conclusão por um caminho diferente. Considere $c = 100$:

$$
\begin{aligned}
f(n) = 2n^2 + 30n + 400 &\le c \, n^2 \\
2n^2 + 30n + 400 &\le 100n^2 \\
\frac{2n^2 + 30n + 400}{n^2} &\le 100 \\
2 + \frac{30}{n} + \frac{400}{n^2} &\le 100 \\
\frac{30}{n} + \frac{400}{n^2} &\le 98
\end{aligned}
$$

A tabela a seguir mostra a evolução de $30/n + 400/n^2$: para $n = 1$ vale $430{,}00$; para $n = 2$, $115{,}00$; para $n = 3$, $54{,}44$; e segue caindo ($32{,}50$; $22{,}00$; $16{,}11$; $12{,}45$; $10{,}00$; ...). A desigualdade passa a valer a partir de $n = 3$.

Logo, $f(n) \le 100\,g(n)$ para todo $n \ge 3$ (aqui $c = 100$ e $n_0 = 3$). Portanto, $f(n) = O(g(n))$.

Note que **o par $(c, n_0)$ não é único**: qualquer par que satisfaça a definição serve para provar a dominação.

### Contraexemplo: f(n) = n² − 100n e g(n) = 200n

$g(n)$ domina assintoticamente $f(n)$? Queremos encontrar números $c$ e $n_0$ tais que $n^2 - 100n \le c \cdot 200n$ para todo $n$ maior que $n_0$:

$$
\begin{aligned}
n^2 - 100n &\le c \cdot 200n \\
\frac{n^2 - 100n}{n} &\le 200c \\
n - 100 &\le 200c \\
n &\le 200c + 100
\end{aligned}
$$

Isso é verdade para todo $n > n_0$? **NÃO!** Qualquer que seja a constante $c$ escolhida, basta tomar $n > 200c + 100$ para violar a desigualdade. Não existem $c$ e $n_0$ que satisfaçam a restrição; logo, $g(n)$ **não** domina assintoticamente $f(n)$ - uma função quadrática nunca é $O$ de uma função linear.

### Resumo da relação entre duas funções

Dadas as funções de crescimento $f(n)$ e $g(n)$:

| Situação | $f(n)$ é $O(g(n))$? | $g(n)$ é $O(f(n))$? |
|---|:---:|:---:|
| $g(n)$ cresce mais | SIM | NÃO |
| $f(n)$ cresce mais | NÃO | SIM |
| Mesma taxa         | SIM | SIM |

---

## Operações com a notação Big O

Regras algébricas úteis para manipular expressões com $O$ ($c$ = constante):

- $f(n) = O(f(n))$
- $c \cdot O(f(n)) = O(f(n))$
- $O(f(n)) + O(f(n)) = O(f(n))$
- $O(O(f(n))) = O(f(n))$
- $O(f(n)) + O(g(n)) = O(\max(f(n), g(n)))$
- $O(f(n)) \cdot O(g(n)) = O(f(n) \cdot g(n))$
- $f(n) \cdot O(g(n)) = O(f(n) \cdot g(n))$

**Exemplo:** suponha um algoritmo com três trechos cujos tempos de execução são $O(n)$, $O(n^2)$ e $O(n \log n)$, respectivamente. O tempo de execução do algoritmo é $O(n) + O(n^2) + O(n \log n)$. O tempo dos dois primeiros trechos é $O(\max(n, n^2)) = O(n^2)$; o tempo de todos os três trechos é então $O(\max(n^2, n \log n)) = O(n^2)$.

---

## Notação Ω (Big Ômega)

Da mesma maneira que a notação $O$ fornece um limite assintótico **superior** para uma função, a notação $\Omega$ nos dá um limite assintótico **inferior**. Para uma função $g(n)$, denota-se $\Omega(g(n))$ - lê-se "big ômega de $g$ de $n$".

Sejam $f(n) \ge 0$ e $g(n) \ge 0$ duas funções.

**Definição:** $f(n) = \Omega(g(n))$ se existirem constantes positivas $c$ e $n_0$ tais que, para todo $n \ge n_0$:

$$f(n) \ge c \cdot g(n)$$

Diz-se que $g(n)$ é um **limite assintótico inferior** para $f(n)$. Para todos os valores de $n$ em $n_0$ ou à direita de $n_0$, o valor de $f(n)$ encontra-se em $c \cdot g(n)$ ou acima dele.

*Figura: curvas $f(n)$ e $c \cdot g(n)$; à direita de $n_0$, $f(n)$ fica sempre acima de $c \cdot g(n)$. A região $n < n_0$ está marcada como "não importa".*

**Exemplos** (cada pertinência vale porque existe $c$ que satisfaz a desigualdade para $n$ grande):

| Afirmação | Desigualdade que a justifica |
|---|---|
| $n^4 \in \Omega(n^3)$ | $n^4 \ge c \, n^3$ |
| $n \in \Omega(1)$ | $n \ge c \cdot 1$ |
| $3\log(n) \in \Omega(\log(n))$ | $3\log(n) \ge c \log(n)$ |
| $1 \in \Omega(1)$ | $1 \ge c \cdot 1$ |
| $n! \in \Omega(2^n)$ | $n! \ge c \, 2^n$ |

---

## Notação Θ (Big Theta)

Sejam $f(n) \ge 0$ e $g(n) \ge 0$ duas funções.

**Definição:** $f(n) = \Theta(g(n))$ se existirem constantes positivas $c_1$, $c_2$ e $n_0$ tais que, para todo $n \ge n_0$:

$$c_1 \, g(n) \le f(n) \le c_2 \, g(n)$$

Observações:

- Uma função $f(n)$ pertence ao conjunto $\Theta(g(n))$ se existirem constantes positivas $c_1$ e $c_2$ tais que ela possa ser "encaixada" entre $c_1 g(n)$ e $c_2 g(n)$, para um valor de $n$ suficientemente grande.
- Como $\Theta(g(n))$ é um conjunto, podemos escrever $f(n) \in \Theta(g(n))$; em geral escrevemos $f(n) = \Theta(g(n))$.
- $\Theta(g(n))$ lê-se "big theta de $g$ de $n$".
- Para todo $n \ge n_0$, a função $f(n)$ é igual a $g(n)$ **dentro de um fator constante**. Dizemos que $g(n)$ é um **limite assintoticamente restrito** (*asymptotically tight bound*) para $f(n)$.

*Figura: curvas $c_1 g(n)$, $f(n)$ e $c_2 g(n)$; à direita de $n_0$, $f(n)$ fica sempre entre as duas curvas. A região $n < n_0$ está marcada como "não importa".*

O que podemos concluir sobre $f(n) = \Theta(g(n))$? A caracterização central:

$$f(n) \in \Theta(g(n)) \iff f(n) \in O(g(n)) \text{ e } f(n) \in \Omega(g(n))$$

Ou seja, $\Theta$ é exatamente a interseção do limite superior com o limite inferior.

---

## Análise de algoritmos

A análise de algoritmos procura estimar o consumo de tempo de um algoritmo em função do tamanho, digamos $n$, de sua entrada. Suponha que $f(n)$ é o consumo de tempo de um algoritmo A para um certo problema e $g(n)$ é o consumo de tempo de um algoritmo B para o mesmo problema. Para comparar as eficiências de A e B, a análise de algoritmos estuda o comportamento de $f$ e $g$ para valores **grandes** de $n$:

- Se $f(n) = O(g(n))$, o algoritmo A é considerado **pelo menos tão eficiente** quanto B.
- Se, além disso, $f(n)$ **não** está em $\Theta(g(n))$, o algoritmo A é considerado **mais eficiente** que B.

As funções mais comuns na análise de algoritmos são $\log n$, $n$, $n \log n$, $n^2$ e $n^3$. A tabela abaixo mostra os valores dessas funções para $n$ entre $10^3$ e $10^7$ (logaritmo na base 10, para simplificar). Cada função da tabela é dominada pela seguinte, e esse efeito cresce com o valor de $n$:

| $n$ | $\log n$ | $n \log n$ | $n^2$ | $n^3$ |
|---:|---:|---:|---:|---:|
| $10^3$ | 3 | $3 \cdot 10^3$ | $10^6$    | $10^9$    |
| $10^4$ | 4 | $4 \cdot 10^4$ | $10^8$    | $10^{12}$ |
| $10^5$ | 5 | $5 \cdot 10^5$ | $10^{10}$ | $10^{15}$ |
| $10^6$ | 6 | $6 \cdot 10^6$ | $10^{12}$ | $10^{18}$ |
| $10^7$ | 7 | $7 \cdot 10^7$ | $10^{14}$ | $10^{21}$ |

---

## Comparando limites

A notação $O$ **não é tão precisa**, apesar de fornecer informações sobre a complexidade do algoritmo. Por exemplo, para a função $n$, todas as pertinências abaixo são verdadeiras:

$$n \in O(n), \quad n \in O(n \log n), \quad n \in O(n^2), \quad n \in O(n^3), \quad n \in O(n^5), \quad n \in O(n^{1000}), \quad n \in O(2^n), \quad n \in O(n!)$$

Na hierarquia de crescimento

$$1 < \log(n) < \sqrt{n} < n < n\log(n) < n^2 < n^3 < 2^n < 3^n < n!$$

todas as funções a partir de $n$ (incluindo o próprio $n$) são **limites superiores** de $n$.

Da mesma forma para a notação $\Omega$: $n \in \Omega(n)$, $n \in \Omega(\sqrt{n})$, $n \in \Omega(\log(n))$ e $n \in \Omega(1)$ - todas as funções até $n$ (incluindo o próprio $n$) são **limites inferiores** de $n$.

Sendo assim, a notação $\Theta$ é **preferida**, pois fornece uma informação mais **justa**: a complexidade fica limitada entre os limites superior e inferior. Para o exemplo, $n \in \Theta(n)$ - $n$ é, ao mesmo tempo, limite superior e inferior para $n$.

*Figura: gráfico com regiões coloridas de taxas de crescimento (de $O(1)$ até $O(n!)$); a hierarquia acima é destacada com a posição de $n$ marcada, mostrando quais funções servem de limite superior (à direita) e inferior (à esquerda).*

---

## Evitando confusão: casos × notações

Não confundir **pior caso** e **melhor caso** com as notações assintóticas $\Omega(n)$ e $O(n)$:

- É possível utilizar **qualquer** notação para representar o pior caso e o melhor caso!
- $\Omega(n)$ e $O(n)$ são notações para representar **limites das funções**, não sinônimos de "melhor caso" e "pior caso".

### Exemplo: busca sequencial

Considere a busca sequencial no vetor abaixo:

```text
índice:  0   1   2   3   4   5   6   7   8   9  10
valor:   2   4   5   7  10  12  18  20  21  22  28
```

- **Melhor caso** - quando o elemento procurado é o primeiro.
- **Pior caso** - quando o elemento procurado é o último (ou não existe).

Cada caso é uma função bem definida do tamanho da entrada e, portanto, admite as três notações:

| Caso | $O$ | $\Omega$ | $\Theta$ |
|---|:---:|:---:|:---:|
| Melhor caso | $O(1)$ | $\Omega(1)$ | $\Theta(1)$ |
| Pior caso   | $O(n)$ | $\Omega(n)$ | $\Theta(n)$ |

### Exemplo: pior caso n², melhor caso n

Suponha que um algoritmo, no pior caso, tem tempo de execução $n^2$ e, no melhor caso, tempo de execução $n$. Para a função do pior caso, as três afirmações valem - $n^2 \in O(n^2)$, $n^2 \in \Omega(n^2)$ e $n^2 \in \Theta(n^2)$ - pois:

$$
\begin{aligned}
n^2 \in O(n^2)?      &\quad n^2 \le c\,n^2 \text{, vale com } c = 1 \\
n^2 \in \Omega(n^2)? &\quad n^2 \ge c\,n^2 \text{, vale com } c = 1 \\
n^2 \in \Theta(n^2)? &\quad c_1 n^2 \le n^2 \le c_2 n^2 \text{, vale com } c_1 = c_2 = 1
\end{aligned}
$$

### Afirmações sobre o algoritmo sem menção de caso

Quando dizemos:

- "O tempo do algoritmo Busca Sequencial é $O(n)$", **sem menção de caso específico**, a afirmação se refere a **todas as instâncias**, e é verdade que o tempo de qualquer instância é menor ou igual ao tempo de execução do pior caso.
- "O tempo do algoritmo Busca Sequencial é $\Omega(1)$", **sem menção de caso específico**, a afirmação se refere a **todas as instâncias**, e é verdade que o tempo de qualquer instância é maior ou igual ao tempo de execução do melhor caso.

---

## Exercícios

### Questão 1

Ao compararmos as funções $f(n) = n^2 + 10$ e $g(n) = 100n^2$, qual delas possui maior custo computacional? Qual delas possui maior complexidade?

**Resolução:** Para valores pequenos de $n$, $g(n)$ assume valores numéricos muito maiores (por exemplo, em $n = 10$: $f(10) = 110$ e $g(10) = 10000$). Porém, a Análise de Algoritmos ignora os valores pequenos e concentra-se nos valores enormes de $n$: ambas as funções têm a mesma taxa de crescimento (quadrática), pois constantes multiplicativas e termos aditivos de ordem inferior não alteram a ordem assintótica. Portanto, **as duas funções possuem a mesma complexidade**, de ordem $n^2$ - nenhuma é assintoticamente mais custosa que a outra: $f(n) = \Theta(g(n))$.

### Questão 2

Sejam $f(n) = 2n^2 + 30n + 400$ e $g(n) = n^2$. $g(n)$ domina assintoticamente $f(n)$?

**Resolução:** Sim. Observe que para todo $n$ positivo:

$$
\begin{aligned}
f(n) &= 2n^2 + 30n + 400 \\
     &\le 2n^2 + 30n^2 + 400n^2 \\
     &= 432n^2 = 432\,g(n)
\end{aligned}
$$

Logo $f(n) \le 432\,g(n)$ para todo $n \ge 1$, e com $c = 432$, $n_0 = 1$ a definição é satisfeita: $f(n) = O(g(n))$. Alternativamente, com $c = 100$: dividindo $2n^2 + 30n + 400 \le 100n^2$ por $n^2$ obtém-se $30/n + 400/n^2 \le 98$, que vale para todo $n \ge 3$; portanto $f(n) \le 100\,g(n)$ para $n \ge 3$, confirmando $f(n) = O(g(n))$ com $c = 100$ e $n_0 = 3$.

### Questão 3

Sejam $f(n) = n^2 - 100n$ e $g(n) = 200n$. $g(n)$ domina assintoticamente $f(n)$?

**Resolução:** Queremos $c$ e $n_0$ tais que $n^2 - 100n \le c \cdot 200n$ para todo $n > n_0$. Dividindo por $n$:

$$
\begin{aligned}
\frac{n^2 - 100n}{n} &\le 200c \\
n - 100 &\le 200c \\
n &\le 200c + 100
\end{aligned}
$$

Isso teria de valer para **todo** $n > n_0$, mas para qualquer $c$ fixo a desigualdade falha assim que $n > 200c + 100$. **NÃO** existem $c$ e $n_0$ que satisfaçam a restrição; logo, $g(n)$ não domina assintoticamente $f(n)$.

### Questão 4

Um algoritmo tem, no pior caso, tempo de execução $n^2$ e, no melhor caso, tempo de execução $n$. Verifique se $n^2 \in O(n^2)$, $n^2 \in \Omega(n^2)$ e $n^2 \in \Theta(n^2)$.

**Resolução:** As três pertinências são verdadeiras:

- $n^2 \in O(n^2)$: precisa-se de $n^2 \le c\,n^2$; vale com $c = 1$ para todo $n \ge 1$.
- $n^2 \in \Omega(n^2)$: precisa-se de $n^2 \ge c\,n^2$; vale com $c = 1$ para todo $n \ge 1$.
- $n^2 \in \Theta(n^2)$: precisa-se de $c_1 n^2 \le n^2 \le c_2 n^2$; vale com $c_1 = c_2 = 1$ ($n^2 \le 1 \cdot n^2$ e $n^2 \ge 1 \cdot n^2$).

Isso ilustra que pior caso e melhor caso são funções, e cada uma admite as três notações - as notações descrevem limites de funções, não casos.

### Questão 5

Mostre que $7n + 12 = O(n)$.

**Resolução:** pela definição de Big O, precisamos exibir constantes positivas $c$ e $n_0$ tais que $7n + 12 \le c \cdot n$ para todo $n \ge n_0$. Usamos a técnica de majorar cada termo pelo termo dominante: para $n \ge 1$ vale $12 \le 12n$, logo:

$$
\begin{aligned}
7n + 12 &\le 7n + 12n \\
        &= 19n
\end{aligned}
$$

Portanto $7n + 12 \le 19 \cdot n$ para todo $n \ge 1$. As constantes $c = 19$ e $n_0 = 1$ satisfazem a definição, logo $7n + 12 = O(n)$. $\blacksquare$

### Questão 6

Mostre que $n^3 + 2n = \Theta(n^3)$.

**Resolução:** pela relação entre as notações, basta provar que $n^3 + 2n \in O(n^3)$ **e** $n^3 + 2n \in \Omega(n^3)$, exibindo constantes $c_1$, $c_2$ e $n_0$ tais que $c_1 n^3 \le n^3 + 2n \le c_2 n^3$ para todo $n \ge n_0$.

**Limite superior** ($O$): majorando $2n$ por $2n^3$, o que vale para $n \ge 1$:

$$
\begin{aligned}
n^3 + 2n &\le n^3 + 2n^3 \\
         &= 3n^3
\end{aligned}
$$

Logo $n^3 + 2n \le 3n^3$ para $n \ge 1$, e $n^3 + 2n = O(n^3)$ com $c_2 = 3$.

**Limite inferior** ($\Omega$): como $2n \ge 0$ para todo $n \ge 0$:

$$
\begin{aligned}
n^3 + 2n &\ge n^3 \\
         &= 1 \cdot n^3
\end{aligned}
$$

Logo $n^3 + 2n \ge 1 \cdot n^3$ para $n \ge 1$, e $n^3 + 2n = \Omega(n^3)$ com $c_1 = 1$.

Como a função está encaixada entre $1 \cdot n^3$ e $3 \cdot n^3$ para todo $n \ge 1$, as constantes $c_1 = 1$, $c_2 = 3$ e $n_0 = 1$ satisfazem a definição de Θ, portanto $n^3 + 2n = \Theta(n^3)$. $\blacksquare$

### Questão 7

Determine qual função cresce mais rapidamente: $n \log n$ ou $n^{1.5}$.

**Resolução:** como ambas têm o fator comum $n$, escrevemos $n^{1.5} = n \cdot n^{0.5} = n\sqrt{n}$ e comparamos os fatores restantes: $\log n$ contra $\sqrt{n}$. Pela hierarquia de crescimento, $\log n < \sqrt{n}$ - a raiz quadrada domina assintoticamente o logaritmo. Confirmamos analisando a razão entre as funções quando $n \to \infty$:

$$
\begin{aligned}
\lim_{n \to \infty} \frac{n^{1.5}}{n \log n} &= \lim_{n \to \infty} \frac{\sqrt{n}}{\log n} \\
&= \lim_{n \to \infty} \frac{2^{k/2}}{k} \quad \text{(substituindo } n = 2^k,\ \log_2 n = k\text{)} \\
&= \infty
\end{aligned}
$$

pois a exponencial $2^{k/2}$ domina qualquer polinômio em $k$. A razão cresce sem limite, ou seja, $n^{1.5}$ deixa $n \log n$ para trás. Numericamente: para $n = 10^6$ (com $\log_2$), $n \log n \approx 2 \times 10^7$ enquanto $n^{1.5} = 10^9$ - cerca de 50 vezes maior, e a diferença só aumenta.

Conclusão: $n^{1.5}$ **cresce mais rapidamente**. Em notação assintótica: $n \log n \in O(n^{1.5})$, mas $n^{1.5} \notin O(n \log n)$. $\blacksquare$

### Questão 8

Ordene por taxa de crescimento: $n$, $\log n$, $n^2$, $n!$ e $2^n$.

**Resolução:** basta posicionar cada função na hierarquia de crescimento clássica ($1 < \log n < \sqrt{n} < n < n \log n < n^2 < n^3 < 2^n < 3^n < n!$). A ordem pedida, da que cresce mais devagar para a que cresce mais rápido, é:

$$\log n < n < n^2 < 2^n < n!$$

Justificativa de cada comparação:

- $\log n < n$: o logaritmo é dominado por qualquer polinômio - $\log n \le c \cdot n$ para $c = 1$, $n \ge 1$, mas $n \notin O(\log n)$;
- $n < n^2$: $n \le n^2$ para $n \ge 1$, e a recíproca falha ($n^2 \notin O(n)$, mesmo argumento da divisão por $n$ visto no contraexemplo da Notação Big O);
- $n^2 < 2^n$: qualquer exponencial de base maior que 1 domina qualquer polinômio (a razão $2^n / n^2$ cresce sem limite);
- $2^n < n!$: o fatorial domina a exponencial - a partir de $n \ge 4$, cada novo fator do produto $n! = 1 \cdot 2 \cdot 3 \cdots n$ é maior que o fator constante 2 de $2^n$, logo $n! \in \Omega(2^n)$ e $2^n \notin \Omega(n!)$.

Verificação numérica com $n = 10$: $\log_2 10 \approx 3{,}3$; $n = 10$; $n^2 = 100$; $2^{10} = 1024$; $10! = 3\,628\,800$ - a ordem se confirma e as distâncias explodem conforme $n$ cresce. $\blacksquare$

---

## Referências

- Paulo Feofiloff - <https://www.ime.usp.br/~pf/analise_de_algoritmos/aulas/Oh.html>
- CORMEN, T. H.; LEISERSON, C. E.; RIVEST, R. L.; STEIN, C. **Algoritmos**. 3ª edição, Elsevier, 2012.
- Videoaula do Prof. Abdul Bari - <https://www.youtube.com/watch?v=0IAPZzGSbME&list=PLDN4rrl48XKpZkf03iYFl-O29szjTrs_O>
