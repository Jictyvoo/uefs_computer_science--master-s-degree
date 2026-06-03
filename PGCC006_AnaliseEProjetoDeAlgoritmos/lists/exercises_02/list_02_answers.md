# Lista de Exercícios 02 - Respostas

**PGCC006 - Análise e Projeto de Algoritmos**
**Prof. Matheus Giovanni Pires**

> [!info] Padrão de resolução
> Usamos as definições formais: $f \in O(g)$ se $f$ é majorada por $c\,g$; $f \in \Omega(g)$ se é minorada por $c\,g$;
> e $f \in \Theta(g)$ quando vale $O$ **e** $\Omega$. Constantes multiplicativas são irrelevantes e o termo de maior
> crescimento domina. Em vários itens o limite do quociente $\lim_{n\to\infty} f/g$ resolve a classificação.

---

## Questão 01

> [!question] Enunciado
> Verifique se cada afirmação é **verdadeira** ou **falsa**. Justifique.

### a) $10^{56}\,n^2 \in O(n^2)$

Pela definição de Big-O, basta exibir $c > 0$ com $10^{56}n^2 \le c\,n^2$. Dividindo por $n^2$:

$$
10^{56} \le c \quad \Rightarrow \quad c = 10^{56}
$$

**Verdadeiro** - uma constante multiplicativa não altera a ordem de crescimento.

### b) $10^{56}\,n^2 \in O(n^3)$

Procuramos $c > 0$ com $10^{56}n^2 \le c\,n^3$. Dividindo por $n^2$ obtemos $10^{56} \le c\,n$, satisfeito para
todo $n \ge 1$ com $c = 10^{56}$. Equivalentemente:

$$
\lim_{n \to \infty} \frac{10^{56}n^2}{n^3} = \lim_{n \to \infty} \frac{10^{56}}{n} = 0
$$

**Verdadeiro** - uma função é $O$ de qualquer outra que cresça mais rápido.

### c) $10^{56}\,n^2 \in O(n)$

Exigiria $10^{56}n^2 \le c\,n$, isto é, $10^{56}n \le c$ para todo $n$ - impossível, pois o lado esquerdo é ilimitado:

$$
\lim_{n \to \infty} \frac{10^{56}n^2}{n} = \lim_{n \to \infty} 10^{56}n = \infty
$$

**Falso.**

### d) $2^{n+1} \in O(2^n)$

$$
2^{n+1} = 2 \cdot 2^n \le c\,2^n \quad (c = 2)
$$

**Verdadeiro** - $2^{n+1}$ é apenas um múltiplo constante de $2^n$.

### e) $2^{2n} \in O(2^n)$

Como $2^{2n} = (2^2)^n = 4^n$, o quociente diverge:

$$
\frac{2^{2n}}{2^n} = 2^n \xrightarrow{n \to \infty} \infty
$$

**Falso** - não existe constante que limite $4^n$ por $c\,2^n$.

### f) $n \in O(n^3)$

Dividindo $n \le c\,n^3$ por $n$ resta $1 \le c\,n^2$, válido para $n \ge 1$ com $c = 1$:

$$
\lim_{n \to \infty} \frac{n}{n^3} = \lim_{n \to \infty} \frac{1}{n^2} = 0
$$

**Verdadeiro.**

> [!success] Gabarito da Questão 01
> | a | b | c | d | e | f |
> |:-:|:-:|:-:|:-:|:-:|:-:|
> | V | V | F | V | F | V |

---

## Questão 02

> [!question] Enunciado
> Verifique se $A = O(B)$, $A = \Omega(B)$ e $A = \Theta(B)$, onde $k$, $d$ e $m$ são **constantes**. Justifique.

### Par 1 - $A = n^k$, $\;B = d^n$ (com $d > 1$)

Toda função **polinomial** cresce mais devagar que uma **exponencial** de base $> 1$:

$$
\lim_{n \to \infty} \frac{n^k}{d^n} = 0
$$

Logo existe $c$ com $n^k \le c\,d^n$ ($A = O(B)$), mas o quociente tendendo a zero impede $A = \Omega(B)$ - e,
portanto, $A \neq \Theta(B)$.

> [!check] $A = O(B)$ &nbsp;•&nbsp; $A \neq \Omega(B)$ &nbsp;•&nbsp; $A \neq \Theta(B)$

### Par 2 - $A = 2^n$, $\;B = 2^{n/2}$

$$
\frac{2^n}{2^{n/2}} = 2^{n/2} \xrightarrow{n \to \infty} \infty
$$

$A$ cresce mais rápido: vale $2^n \ge c\,2^{n/2}$ com $c = 1$ ($A = \Omega(B)$), mas não $A = O(B)$ - e,
portanto, $A \neq \Theta(B)$.

> [!check] $A = \Omega(B)$ &nbsp;•&nbsp; $A \neq O(B)$ &nbsp;•&nbsp; $A \neq \Theta(B)$

### Par 3 - $A = d\,n^{\log_2 m}$, $\;B = k\,n^{\log_2 m}$

Mesma função $n^{\log_2 m}$ a menos das constantes:

$$
\frac{A}{B} = \frac{d\,n^{\log_2 m}}{k\,n^{\log_2 m}} = \frac{d}{k} \quad (\text{constante positiva})
$$

A razão constante garante simultaneamente $O$ e $\Omega$.

> [!check] $A = O(B)$ &nbsp;•&nbsp; $A = \Omega(B)$ &nbsp;•&nbsp; $A = \Theta(B)$

### Par 4 - $A = k^d$, $\;B = \log_2 n$

$k^d$ é uma **constante** $C$; $\log_2 n$ cresce sem limite:

$$
\lim_{n \to \infty} \frac{k^d}{\log_2 n} = 0
$$

Logo $A = O(B)$, mas não $A = \Omega(B)$ - e, portanto, $A \neq \Theta(B)$.

> [!check] $A = O(B)$ &nbsp;•&nbsp; $A \neq \Omega(B)$ &nbsp;•&nbsp; $A \neq \Theta(B)$

---

> [!summary] Resumo da Questão 02
> | $A$ | $B$ | $O(B)$ | $\Omega(B)$ | $\Theta(B)$ |
> |---|---|:-:|:-:|:-:|
> | $n^k$ | $d^n$ | Sim | Não | Não |
> | $2^n$ | $2^{n/2}$ | Não | Sim | Não |
> | $d\,n^{\log_2 m}$ | $k\,n^{\log_2 m}$ | Sim | Sim | Sim |
> | $k^d$ | $\log_2 n$ | Sim | Não | Não |
