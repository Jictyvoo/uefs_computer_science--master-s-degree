# Força Bruta

> Introdução à estratégia de projeto de algoritmos por **força bruta** (busca exaustiva): definição, vantagens e desvantagens, e cinco estudos de caso clássicos - máximo divisor comum, elementos únicos, busca linear, par de pontos mais próximo e *string matching* - com pseudocódigo e análise de complexidade de cada um.

## Estratégias de projeto de algoritmos

A força bruta é a primeira de uma família de estratégias gerais para projetar algoritmos, que serão vistas ao longo do curso:

- **Força Bruta** (*Brute Force*)
- Dividir e Conquistar (*Divide and Conquer*)
- Diminuir e Conquistar (*Decrease and Conquer*)
- Transformar e Conquistar (*Transform and Conquer*)
- Compromisso Tempo-Espaço (*Space and Time Tradeoffs*)
- Estratégia Gulosa (*Greedy*)
- Programação Dinâmica (*Dynamic Programming*)
- Voltando Atrás (*Backtracking*)
- Ramificar e Limitar (*Branch and Bound*)
- Algoritmos de Aproximação

---

## O que é força bruta

*Figura: uma imagem alude ao mito de Sísifo empurrando a pedra montanha acima, ao lado de um print de terminal executando a ferramenta Hydra (THC-Hydra) em um ataque de força bruta contra um formulário de login HTTP - múltiplas tentativas de senha (`login: admin`, `password: ...`) até encontrar as credenciais válidas. É um exemplo real e bem conhecido de força bruta na área de segurança da informação: testar exaustivamente combinações de senha até acertar, sem usar nenhuma informação estrutural do problema.*

Também conhecida como **busca exaustiva**, a força bruta explora total ou parcialmente **todas as possibilidades de solução** para o problema: promove uma travessia completa (ou parcial) no espaço de busca do problema para obter uma solução. Durante a busca, é possível **não explorar partes do espaço de busca**, se for possível determinar que essas partes não têm qualquer possibilidade de conter a solução necessária (ideia que será refinada em estratégias como *backtracking* e *branch and bound*).

Características gerais:

- É geralmente uma das estratégias **mais fáceis e diretas** de aplicar: a solução deriva diretamente do enunciado do problema e das definições dos conceitos envolvidos.
- Costuma ser a **primeira ideia** de solução de um problema.
- É aplicável a uma **ampla variedade de problemas**.
- Raramente proporciona algoritmos eficientes ou brilhantes, mas é uma importante estratégia de projeto: em geral os algoritmos resultantes executam em tempo aceitável apenas para **instâncias muito pequenas**.
- Em muitos casos existem algoritmos melhores, mas em alguns casos a força bruta é a **única solução conhecida**.

### Vantagens e desvantagens

| Vantagens | Desvantagens |
|---|---|
| Ampla aplicabilidade | Raramente fornece algoritmos eficientes |
| Simplicidade | Não produz algoritmos tão criativos quanto outras técnicas de projeto |
| Fornece algoritmos relativamente bons para alguns problemas | |
| Serve de *baseline* de comparação para outros algoritmos | |

### Casos de uso estudados

1. Máximo divisor comum (MDC)
2. Elementos únicos
3. Busca sequencial (busca linear)
4. *Closest-pair* (par de pontos mais próximo)
5. *String matching*

---

## Máximo divisor comum (MDC)

**Definição:** dados dois números inteiros positivos e diferentes de zero $m$ e $n$, o máximo divisor comum $\gcd(m, n)$ é o maior número que divide ambos os números $m$ e $n$.

### Solução por força bruta

A ideia direta: começar do maior candidato possível, $\min(m, n)$, e decrementar até achar um valor que divida os dois números simultaneamente.

```text
Algoritmo 1: gcd(m, n)
t ← min(m, n)
while t > 0 do
    if m mod t = 0 AND n mod t = 0 then
        break
    end
    t ← t - 1
end
return t
```

Traço de execução para $\gcd(60, 24)$:

| $t$ | $m \bmod t$ | $n \bmod t$ |
|---|---|---|
| 24 | 12 | 0 |
| 23 | 14 | 1 |
| 22 | 16 | 2 |
| ... mais 10 passos ... | | |
| 12 | 0 | 0 |

São necessárias 13 iterações até encontrar $t = 12$. No pior caso (números primos entre si), o laço percorre todos os valores de $\min(m,n)$ até 1, ou seja, custo $O(\min(m, n))$.

### Algoritmo de Euclides

Criado por Euclides de Alexandria (300 a.C.), baseia-se na identidade:

$$\gcd(m, n) = \gcd(n, m \bmod n)$$

```text
Algoritmo 2: gcd(m, n)
while n > 0 do
    r ← m mod n
    m ← n
    n ← r
end
return m
```

Traço de execução para $\gcd(60, 24)$:

| $r$ | $m$ | $n$ |
|---|---|---|
| 12 | 24 | 12 |
| 0 | 12 | 0 |

Em apenas 2 iterações chega-se a $\gcd(60, 24) = 12$, contra os 13 passos da força bruta - um exemplo de como um algoritmo baseado em uma propriedade matemática do problema supera a busca exaustiva. (O algoritmo de Euclides executa em $O(\log \min(m, n))$ iterações.)

---

## Elementos únicos

**Definição:** dada uma lista de elementos $A$, verificar se todos os elementos em $A$ são distintos (não há elementos repetidos).

### Força bruta: comparar todos os pares

Compara-se cada elemento com todos os que vêm depois dele (índices $i$ e $j$ percorrendo os pares):

```text
Algoritmo 3: UniqueElements(A)
for i ← 0; i < n-1; i++ do
    for j ← i+1; j < n; j++ do
        if A[i] = A[j] then
            return false
        end
    end
end
return true
```

*Figura: vetor `[20, 4, 15, 7, 10]` com ponteiros $i$ e $j$ marcando o par comparado.*

**Complexidade:** $\Theta(n^2)$ - o número de pares comparados no pior caso é $\sum_{i=0}^{n-2}(n-1-i) = \frac{n(n-1)}{2}$.

### Melhorando com ordenação

Se a lista for ordenada primeiro, elementos repetidos ficam **adjacentes**; basta uma única varredura comparando vizinhos:

```text
Algoritmo 4: UniqueElementsSort(A)
A ← sort(A)                    // Θ(n log n)
for i ← 1; i < n; i++ do       // Θ(n)
    if A[i-1] = A[i] then
        return false
    end
end
return true
```

*Figura: `[20, 4, 15, 7, 10]` vira `[4, 7, 10, 15, 20]` após a ordenação; o índice $i$ varre comparando `A[i-1]` com `A[i]`.*

**Complexidade:** $\Theta(n \log n) + \Theta(n) = \Theta(n \log n)$, dominada pela ordenação.

### Melhorando com tabela hash

Com um conjunto hash, cada elemento é testado e inserido em tempo constante esperado:

```text
Algoritmo 5: UniqueElementsHash(A)
HashSet H ← ∅
for i ← 0; i < n; i++ do       // Θ(n)
    if A[i] ∈ H then           // Θ(1)
        return false           // Θ(1)
    end
    H.add(A[i])                // Θ(1)
end
return true
```

**Complexidade:** $\Theta(n)$ - troca-se tempo por espaço (a tabela hash usa $O(n)$ de memória extra), um exemplo do compromisso tempo-espaço.

### Resumo comparativo

| Abordagem | Complexidade de tempo | Espaço extra |
|---|---|---|
| Força bruta (todos os pares) | $\Theta(n^2)$ | $O(1)$ |
| Ordenar + varredura | $\Theta(n \log n)$ | depende da ordenação |
| Tabela hash | $\Theta(n)$ | $O(n)$ |

---

## Busca linear (busca sequencial)

**Definição:** dada uma lista de elementos e uma chave de busca (*key*), verifique se a chave pertence à lista.

```text
Algoritmo 6: LinearSearch(A, key)
for each a ∈ A do
    if a = key then
        return true
    end
end
return false
```

**Complexidade:** $\Theta(n)$ - no pior caso (chave ausente ou na última posição) todos os $n$ elementos são inspecionados.

### Melhorias na busca linear

- **Utilizando sentinela:** insere o elemento procurado (*key*) ao final da lista para eliminar comparações - o laço deixa de testar o limite do vetor a cada iteração, pois a chave sempre será encontrada.
- **Ordenando a lista para depois buscar:** vale a pena? Em quais situações? (ver Exercícios).
- A busca linear é um bom exemplo para ilustrar o método de força bruta, já que a versão melhorada é **apenas um pouco melhor**: a classe de complexidade não muda.

### Busca linear usando sentinela

```text
Algoritmo 7: SentinelLinearSearch(A, key)
A[|A|] ← key          // sentinela: copia a chave para o fim da lista
i ← 0
while A[i] ≠ key do
    i++
end
if i = |A| then
    return false      // só achou a sentinela: chave não está na lista
else
    return true
end
```

*Figura: vetor `[20, 4, 15, 7, 10]` recebe a chave `15` copiada na posição 5 como sentinela; o laço para ao encontrar o primeiro `15`.*

O laço `while` faz **uma única comparação por iteração** (`A[i] ≠ key`), em vez das duas do laço tradicional (comparar com a chave **e** testar `i < n`). A **complexidade continua $\Theta(n)$** - a melhoria é apenas no fator constante.

---

## Par de pontos mais próximo (*closest-pair*)

**Definição:** dado um conjunto de pontos $P$ no plano, encontre o par de pontos em $P$ que estão mais próximos um do outro, usando a distância euclidiana:

$$d(p_i, p_j) = \sqrt{(x_i - x_j)^2 + (y_i - y_j)^2}$$

*Figura: nuvem de pontos no plano cartesiano com o par mais próximo destacado em vermelho.*

A força bruta calcula a distância de **todos os pares** de pontos e guarda o mínimo:

```text
Algoritmo 8: ClosestPair(P)
d ← ∞
for i ← 0; i < |P|-1; i++ do
    for j ← i+1; j < |P|; j++ do
        if sqrt((x_i - x_j)^2 + (y_i - y_j)^2) < d then
            d  ← sqrt((x_i - x_j)^2 + (y_i - y_j)^2)
            p1 ← (x_i, y_i)
            p2 ← (x_j, y_j)
        end
    end
end
return (p1, p2)
```

**Complexidade:** $\Theta(n^2)$, pois são examinados $\frac{n(n-1)}{2}$ pares. (Existe solução $\Theta(n \log n)$ por dividir e conquistar, vista mais adiante no curso. Uma otimização simples da força bruta é comparar distâncias ao quadrado, evitando a raiz quadrada - a ordem relativa das distâncias se mantém.)

---

## *String Matching*

**Definição:** dada uma string de $n$ caracteres chamada $T$ (texto) e uma string de $m$ caracteres chamada $P$ (padrão), onde $m \le n$, retorne verdadeiro se $P$ está contida em $T$.

**Algoritmo força bruta:**

- Procure o primeiro caractere de $P$ em $T$ e depois compare par a par.
- Caso não encontre (algum caractere difira), desloque o padrão uma posição e inicie a busca novamente.

### Traço de execução

A busca do padrão `TESTE` no texto `E UM TESTE` ($n = 10$, $m = 5$) ilustra cada deslocamento da esquerda para a direita. Em cada alinhamento, a comparação para no primeiro caractere divergente; no alinhamento final todos os caracteres casam:

```text
Texto:   E _ U M _ T E S T E        (_ = espaço)

Desl. 0: T E S T E                  T≠E   → falha na 1ª comparação
Desl. 1:   T E S T E                T≠_   → falha na 1ª comparação
Desl. 2:     T E S T E              T≠U   → falha na 1ª comparação
Desl. 3:       T E S T E            T≠M   → falha na 1ª comparação
Desl. 4:         T E S T E          T≠_   → falha na 1ª comparação
Desl. 5:           T E S T E        T,E,S,T,E casam → sucesso
```

São $n - m + 1 = 6$ alinhamentos possíveis; o padrão é encontrado no deslocamento 5.

### Algoritmo e complexidade

```text
Algoritmo 9: StringMatching(P, T)
m ← |P|
n ← |T|
for i ← 0; i ≤ n-m; i++ do         // Θ(n - m + 1) deslocamentos
    for j ← 0; j < m; j++ do       // Θ(m) comparações por deslocamento
        if T[i+j] ≠ P[j] then
            break
        end
    end
    if j == m then
        return i                   // padrão encontrado no deslocamento i
    else
        return -1
    end
end
```

> **Observação:** este pseudocódigo apresenta uma imprecisão de controle de fluxo. A rigor, o `return -1` deve ocorrer somente **após** o laço externo esgotar todos os deslocamentos (como está, o algoritmo abandonaria a busca no primeiro alinhamento que falha); a intenção do algoritmo é: se `j == m` após o laço interno, retorna `i`; senão, tenta o próximo deslocamento, e retorna `-1` apenas ao final.

**Complexidade:** são $\Theta(n - m + 1)$ deslocamentos, cada um custando até $\Theta(m)$ comparações:

$$
\begin{aligned}
\Theta(n - m + 1) \cdot \Theta(m) &= \Theta(mn - m^2 + m) \\
                                  &= \Theta(mn)
\end{aligned}
$$

Como tipicamente $m \ll n$, o custo é da ordem de $\Theta(mn)$ no pior caso (algoritmos mais sofisticados, como KMP e Boyer-Moore, atingem $O(n + m)$).

---

## Exercícios

### Questão 1

Qual a complexidade de cada um dos algoritmos de força bruta (e de suas melhorias) apresentados?

**Resolução:** (com justificativa)

| Algoritmo | Complexidade | Justificativa |
|---|---|---|
| `UniqueElements` (força bruta) | $\Theta(n^2)$ | laço duplo compara $\frac{n(n-1)}{2}$ pares |
| `UniqueElementsSort` | $\Theta(n \log n) + \Theta(n) = \Theta(n \log n)$ | ordenação domina a varredura linear |
| `UniqueElementsHash` | $\Theta(n)$ | $n$ operações de teste/inserção em $\Theta(1)$ |
| `LinearSearch` | $\Theta(n)$ | inspeciona até $n$ elementos |
| `SentinelLinearSearch` | $\Theta(n)$ | mesma classe; só reduz a constante (1 comparação por iteração) |
| `ClosestPair` | $\Theta(n^2)$ | distância calculada para todos os pares |
| `StringMatching` | $\Theta(n-m+1) \cdot \Theta(m) = \Theta(mn - m^2 + m) = \Theta(mn)$ | $n-m+1$ deslocamentos com até $m$ comparações cada |

### Questão 2

Na busca linear, vale a pena **ordenar a lista para depois buscar**? Em quais situações?

**Resolução:** Ordenar custa $\Theta(n \log n)$, mais caro que a própria busca linear $\Theta(n)$ - para **uma única busca, não vale a pena**. A ordenação compensa quando serão feitas **muitas buscas na mesma lista**: uma vez ordenada, cada busca pode usar busca binária a $\Theta(\log n)$. Para $k$ buscas, comparam-se os custos totais $k \cdot \Theta(n)$ (linear direto) contra $\Theta(n \log n) + k \cdot \Theta(\log n)$ (ordenar e usar busca binária); a partir de $k \approx \log n$ buscas, a versão ordenada passa a ganhar. Também vale a pena quando a lista já é mantida ordenada por outras razões, ou quando as inserções são raras em relação às consultas. Se a lista muda constantemente (muitas inserções/remoções), o custo de manter a ordenação pode anular o ganho.

---

## Referências

- CORMEN, T. H.; LEISERSON, C. E.; RIVEST, R. L.; STEIN, C. **Algoritmos**. 3ª edição, Elsevier, 2012.
- LEVITIN, A. **Introduction to The Design and Analysis of Algorithms**. 3ª edição, Pearson, 2012.
