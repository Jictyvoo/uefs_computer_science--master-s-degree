# Avaliação quantitativa avançada

> Parte 3 do módulo de avaliação de classificadores: resumo das medidas de avaliação, micro/macro médias para
> problemas multiclasse, índice Kappa, classificação com scores e escolha de limiar de confiança, curvas Precision-Recall
> e ROC (com construção passo a passo), AUC, precisão média e avaliação sensível ao custo.

## Resumo das medidas de avaliação

Medidas derivadas da matriz de confusão binária, onde $P$ e $N$ são os totais de amostras positivas e negativas reais,
e $TP$, $TN$, $FP$, $FN$ são os verdadeiros/falsos positivos/negativos:

| Medida                                                        | Fórmula                                                                                |
|---------------------------------------------------------------|----------------------------------------------------------------------------------------|
| *Accuracy* (taxa de reconhecimento)                           | $\frac{TP + TN}{P + N}$                                                                |
| *Error rate* (taxa de erro)                                   | $\frac{FP + FN}{P + N}$                                                                |
| Sensibilidade, *true positive rate*, *recall*                 | $\frac{TP}{P}$                                                                         |
| Especificidade, *true negative rate*                          | $\frac{TN}{N}$                                                                         |
| *Precision*                                                   | $\frac{TP}{TP + FP}$                                                                   |
| $F$, $F_1$, *F-score* (média harmônica de precision e recall) | $\frac{2 \times precision \times recall}{precision + recall}$                          |
| $F_\beta$, com $\beta$ real não negativo                      | $\frac{(1+\beta^2) \times precision \times recall}{\beta^2 \times precision + recall}$ |

*Figura: matriz de confusão 2×2 com classes real/predita (yes/no), totais marginais $P' $ e $N'$ (preditos) e
$P + N$ (geral).*

---

## Micro e macro médias para classificadores multiclasse

Em problemas multiclasse com conjunto de classes $L = \{\lambda_j : j = 1 \ldots q\}$, qualquer medida
binária $B(tp, tn, fp, fn)$ (acurácia, precision, recall, F1...) pode ser agregada de duas formas, tratando cada
classe $\lambda$ no esquema um-contra-todos:

- **Macro média**: calcula-se a medida para cada classe em relação às demais e tira-se a média simples:

$$B_{macro} = \frac{1}{q} \sum_{\lambda=1}^{q} B(tp_\lambda, tn_\lambda, fp_\lambda, fn_\lambda)$$

Dá pesos iguais às classes, independentemente da quantidade de amostras de cada uma; classes raras pesam tanto quanto
classes majoritárias.

- **Micro média**: acumulam-se primeiro os contadores de todas as classes e aplica-se a medida uma única vez sobre os
  totais:

$$B_{micro} = B\left(\sum_{\lambda=1}^{q} tp_\lambda,\; \sum_{\lambda=1}^{q} tn_\lambda,\; \sum_{\lambda=1}^{q} fp_\lambda,\; \sum_{\lambda=1}^{q} fn_\lambda\right)$$

Dá o mesmo peso a cada amostra, independentemente da classe; classes majoritárias dominam o resultado.

A escolha entre micro e macro importa em bases desbalanceadas: macro evidencia desempenho ruim em classes minoritárias;
micro reflete o desempenho global por amostra.

---

## Índice Kappa

O **índice Kappa** estima o sucesso do classificador descontando os acertos obtidos pelo acaso. Compara a acurácia
observada com a acurácia esperada de um classificador aleatório: é a taxa de acerto do classificador na porção em que o
classificador aleatório erra.

$$Kappa = \frac{\text{acurácia observada} - \text{acurácia esperada}}{1 - \text{acurácia esperada}}$$

Uma mesma acurácia observada pode corresponder a qualidades muito diferentes, dependendo do quão fácil seria acertar por
acaso:

| Acurácia observada | Acurácia esperada | Kappa  |
|--------------------|-------------------|--------|
| 0.80               | 0.15              | 0.7647 |
| 0.80               | 0.65              | 0.4285 |
| 0.80               | 0.78              | 0.0909 |

No último caso, embora o classificador acerte 80%, um classificador aleatório já acertaria 78%, e o ganho real
(Kappa $\approx 0.09$) é quase nulo.

---

## Confiança de classificação e escolha de limiar

### Classificação com scores

Muitos classificadores produzem, além do rótulo, um **score** por classe:

- Grau de pertencimento da amostra a cada classe;
- Mais de uma classe pode ser a correta ou uma solução aceitável.

Na classificação binária ou multiclasse com scores:

- Por padrão, a amostra é atribuída à classe de maior escore;
- Alternativamente, usa-se um **limiar** (threshold) para decidir se a amostra pertence ou não a uma classe; esse
  limiar pode inclusive decidir *a quais* classes a amostra pertence (várias classes acima do limiar).

Exemplo com scores para as classes A-E de duas amostras:

|           | A    | B    | C    | D    | E    |
|-----------|------|------|------|------|------|
| Amostra 1 | -    | 0.71 | -    | -    | -    |
| Amostra 2 | 0.32 | 0.88 | 0.05 | 0.75 | 0.55 |

Com limiar de confiança 0.7, a amostra 2 seria atribuída às classes B e D; com limiar 0.3, a A, B, D e E.

### Impacto do limiar

- Confiança = 0.7 (alta): muito rigoroso, com muitos *falsos negativos* (amostras que pertencem à classe ficam de
  fora).
- Confiança = 0.3 (baixa): muito permissivo, com muitos *falsos positivos* (amostras que não pertencem à classe são
  aceitas).

Resta saber qual limiar usar.

### Exemplo numérico

Dez amostras com classe real, classe predita usando confiança mínima 0.5 e a confiança do classificador na classe
positiva. As três últimas colunas mostram a decisão ao variar o limiar:

| Amostra      | Classe real | Predita (conf. 0,5) | Confiança na classe positiva | Limiar 0,8 | Limiar 0,7 | Limiar 0,5 |
|--------------|-------------|---------------------|------------------------------|------------|------------|------------|
| 1            | Y           | Y                   | 0,70                         | N (erro)   | Y          | Y          |
| 2            | Y           | N                   | 0,35                         | N (erro)   | N (erro)   | N (erro)   |
| 3            | N           | Y                   | 0,60                         | N          | N          | Y (erro)   |
| 4            | N           | Y                   | 0,80                         | Y (erro)   | Y (erro)   | Y (erro)   |
| 5            | N           | Y                   | 0,55                         | N          | N          | Y (erro)   |
| 6            | Y           | Y                   | 0,76                         | N (erro)   | Y          | Y          |
| 7            | Y           | Y                   | 0,81                         | Y          | Y          | Y          |
| 8            | N           | N                   | 0,22                         | N          | N          | N          |
| 9            | Y           | N                   | 0,48                         | N (erro)   | N (erro)   | N (erro)   |
| 10           | N           | Y                   | 0,52                         | N          | N          | Y (erro)   |
| Acurácia     |             |                     |                              | 50%        | 70%        | 40%        |

Leitura do resultado:

- Limiar 0,8: muito rigoroso. Rejeita amostras positivas com confiança 0,70-0,76, o que gera muitos falsos negativos
  (amostras 1, 2, 6, 9 viram erros) e acurácia de 50%.
- Limiar 0,5: pouco rigoroso. Aceita negativas com confiança 0,52-0,60, o que gera muitos falsos positivos (amostras 3,
  5, 10) e acurácia de 40%.
- Limiar 0,7: nesse conjunto, o melhor equilíbrio (70%).

### Como escolher o limiar

- O limiar correto é sempre muito difícil de saber;
- Depende da aplicação (custo relativo de FP vs. FN);
- Alternativa: avaliar utilizando diferentes valores de limiar e representar os resultados com curvas:
    - Precision-Recall;
    - ROC (*Receiver Operating Characteristic*).

---

## Curva Precision-Recall

Procedimento:

1. Ordenar as amostras por escore de classificação;
2. Para cada valor do intervalo de limiar desejado ($[min, max]$) ou para cada amostra:
    - Computar $precision = \frac{TP}{TP + FP}$ e $recall = \frac{TP}{TP + FN} = \frac{TP}{P}$;
    - Plotar a curva: recall no eixo $x$ vs. precision no eixo $y$.

*Figura: duas curvas Precision-Recall (A em vermelho, B em azul); A domina B em quase todo o intervalo de recall, ambas
convergindo para precisão próxima de 0.5 quando o recall se aproxima de 1.*

---

## Curva ROC

A curva ROC representa a relação entre **True Positive Rate (TPR)** e **False Positive Rate (FPR)** considerando
múltiplos valores de limiar de confiança. Para um determinado limiar, computam-se:

$$
\begin{aligned}
TPR &= recall_P = \frac{TP}{TP + FN} \quad\Longleftrightarrow\quad sensitivity = \frac{TP}{P} \\
FPR &= \frac{FP}{FP + TN} \quad\Longleftrightarrow\quad 1 - \left(specificity = \frac{TN}{N}\right)
\end{aligned}
$$

*Figura: gráfico FPR × TPR com quatro curvas: a diagonal tracejada (classificador aleatório, "random") e três curvas
progressivamente melhores ("good", "better", "best"); quanto mais próximas do canto superior esquerdo, melhor.*

### Exemplo visual de TPR e FPR

*Figura: dois círculos. O da esquerda (rotulado A) representa as amostras aceitas como positivas com
confiança $\ge \beta$: contém 6 amostras da classe A (positivas) e 4 da classe B (negativas). O da direita (rotulado X)
representa as rejeitadas: 2 A e 4 B.*

Com confiança mínima $\beta$: $TP = 6$, $FN = 2$, $FP = 4$, $TN = 4$, logo

$$TPR = \frac{6}{8} = 0{,}75 \qquad FPR = \frac{4}{8} = 0{,}5$$

### Computando a curva ROC

1. Ordenar amostras por escore de classificação;
2. Para cada valor do intervalo de limiar ($[min, max]$) ou para cada amostra:
    - Computar TPR e FPR;
    - Plotar a curva: FPR (eixo $x$) vs. TPR (eixo $y$).
3. Objetivo geral: alta TPR com baixa FPR.

#### Estratégia 1: cada amostra/posição como limite de confiança

Usando as mesmas 10 amostras do exemplo de limiar (5 positivas, 5 negativas), ordenadas por probabilidade da classe
positiva. A cada rank $k$, as $k$ primeiras amostras são preditas como positivas (Yes) e as demais como negativas (No):

| Amostra | Classe real | Prob. classe positiva | Rank | TP | FP | TN | FN | FPR  | TPR  |
|---------|-------------|-----------------------|------|----|----|----|----|------|------|
| 7       | Y           | 0,81                  | 1    | 1  | 0  | 5  | 4  | 0,00 | 0,20 |
| 4       | N           | 0,80                  | 2    | 1  | 1  | 4  | 4  | 0,20 | 0,20 |
| 6       | Y           | 0,76                  | 3    | 2  | 1  | 4  | 3  | 0,20 | 0,40 |
| 1       | Y           | 0,70                  | 4    | 3  | 1  | 4  | 2  | 0,20 | 0,60 |
| 3       | N           | 0,60                  | 5    | 3  | 2  | 3  | 2  | 0,40 | 0,60 |
| 5       | N           | 0,55                  | 6    | 3  | 3  | 2  | 2  | 0,60 | 0,60 |
| 10      | N           | 0,52                  | 7    | 3  | 4  | 1  | 2  | 0,80 | 0,60 |
| 9       | Y           | 0,48                  | 8    | 4  | 4  | 1  | 1  | 0,80 | 0,80 |
| 2       | Y           | 0,35                  | 9    | 5  | 4  | 1  | 0  | 0,80 | 1,00 |
| 8       | N           | 0,22                  | 10   | 5  | 5  | 0  | 0  | 1,00 | 1,00 |

Descer o corte uma posição inclui mais uma amostra como positiva. Se ela é realmente positiva, $TP$ aumenta (a curva
sobe: TPR cresce); se é negativa, $FP$ aumenta (a curva anda para a direita: FPR cresce).

*Figura: curva ROC em degraus resultante, passando por (0,00; 0,20), (0,20; 0,20), (0,20; 0,60), (0,40; 0,60), (0,60;
0,60), (0,80; 0,60), (0,80; 0,80), (0,80; 1,00) e (1,00; 1,00).*

#### Estratégia 2: intervalo pré-definido de limiares

Avaliando com limiares no intervalo $[0.0, 1.0]$ em passos de 0,1 (uma linha por limiar em que a partição muda). Com
conf. $\ge 1{,}0$ (e também $\ge 0{,}9$), nenhuma amostra é aceita: $FPR = 0{,}0$ e $TPR = 0{,}0$.

| Limiar | TP | FP | TN | FN | FPR | TPR |
|--------|----|----|----|----|-----|-----|
| 0,8    | 1  | 1  | 4  | 4  | 0,2 | 0,2 |
| 0,7    | 3  | 1  | 4  | 2  | 0,2 | 0,6 |
| 0,6    | 3  | 2  | 3  | 2  | 0,4 | 0,6 |
| 0,5    | 3  | 4  | 1  | 2  | 0,8 | 0,6 |
| 0,4    | 4  | 4  | 1  | 1  | 0,8 | 0,8 |
| 0,3    | 5  | 4  | 1  | 0  | 0,8 | 1,0 |
| 0,2    | 5  | 5  | 0  | 0  | 1,0 | 1,0 |

*Figura: a curva ROC correspondente, que parte de (0,0; 0,0), ponto do limiar mais alto, e segue os mesmos degraus da
estratégia por amostra.*

Na estratégia por amostra a curva tem um ponto por posição do ranking; na estratégia por intervalo, um ponto por valor
de limiar. Com granularidade suficiente, ambas descrevem a mesma curva.

---

## Área abaixo da curva (AUC) e precisão média

Quando as curvas de dois classificadores se cruzam, é difícil identificar o melhor visualmente. Um resumo numérico é a
**AuC** (*Area under the Curve*), a área sob a curva (ROC ou Precision-Recall). Quanto maior, melhor o classificador no
espectro completo de limiares.

*Figura: à esquerda, curvas ROC de A e B com AUC iguais (A: 0.61, B: 0.61); à direita, curvas Precision-Recall dos
mesmos classificadores com AUC diferentes (A: 0.62, B: 0.53).*

O exemplo mostra que dois classificadores podem empatar em AUC-ROC e ainda assim diferir claramente na curva
Precision-Recall; por isso convém reportar ambas, especialmente com classes desbalanceadas.

**Precisão média** (*average precision*): resumo da curva Precision-Recall calculado sobre a curva de 11 pontos. A
precisão (interpolada) é medida nos níveis de recall $0{,}0; 0{,}1; \ldots; 1{,}0$ e a média desses 11 valores é
reportada.

*Figura: curva de 11 pontos decrescente, com precisão de $\approx 0{,}93$ em recall 0 caindo até $\approx 0$ em
recall 1.*

---

## Avaliação sensível ao custo

Erros diferentes têm custos diferentes. A avaliação tradicional trata todos os acertos e erros como equivalentes,
mas na prática cabe perguntar:

- Qual o benefício de classificações corretas? O que é melhor: TP ou TN?
- Como tratar o custo de classificações incorretas? O que é pior: FP ou FN?

Exemplos clássicos de assimetria de custo:

- Investir em um mau negócio (FP) ou deixar de realizar um investimento lucrativo (FN)?
- Não detectar um vazamento de óleo (FN) ou gerar um alarme falso (FP)?
- Não detectar um câncer (FN) ou o custo de uma biópsia negativa (FP)?
- Previsão do tempo: tomar chuva (FN) ou levar o guarda-chuva em vão (FP)?

### Acurácia sensível ao custo

Uma forma de incorporar custos é ponderar a acurácia por classe pelo custo do erro de cada classe:

$$A = \frac{\sum_{i=1}^{k} c_i\, n_i\, a_i}{\sum_{i=1}^{k} c_i\, n_i}$$

onde, para cada classe $i$: $a_i$ é a acurácia da classe, $n_i$ o número de amostras e $c_i$ o custo do erro para
amostras da classe.

Exemplo trabalhado (5 classes, 10 amostras cada):

| Classe          | Custo do erro ($c_i$) | Amostras ($n_i$) | Acurácia ($a_i$)         | $c_i n_i$ | $c_i n_i a_i$ |
|-----------------|-----------------------|------------------|--------------------------|-----------|---------------|
| A               | 1                     | 10               | 0.8                      | 10        | 8             |
| B               | 3                     | 10               | 0.6                      | 30        | 18            |
| C               | 1                     | 10               | 0.9                      | 10        | 9             |
| D               | 1                     | 10               | 1.0                      | 10        | 10            |
| E               | 4                     | 10               | 0.5                      | 40        | 20            |
| Total/Média     |                       |                  | 0.76     (média simples) | 100       | 65            |

$$A = \frac{65}{100} = 0.65$$

A média simples das acurácias é 0.76, mas a acurácia sensível ao custo cai para 0.65: as classes B e E, que têm o
maior custo de erro ($c_B = 3$, $c_E = 4$), são as de pior acurácia (0.6 e 0.5), e o peso delas puxa o resultado para
baixo.

### Dificuldades e treinamento baseado em custo

- Custos dos erros podem não ser conhecidos ou ser difíceis de estimar.
- Alternativa: **treinamento baseado em custo**, em que o balanceamento das amostras das classes direciona o
  aprendizado. Ex.: em classificação binária, utilizando 10× mais amostras de um tipo, o modelo tende a construir uma
  estrutura de decisão que evite o erro nesse tipo de amostra, pois cada erro ali impacta 10× mais a função de perda.

---

## Exercícios

### Questão 1

Construir as curvas ROC (e comparar com a curva Precision-Recall) para os algoritmos abaixo. A base tem 100 amostras,
das quais 5 são da classe positiva. Para cada algoritmo é dado o *rank* (posição no ranking de saída, ordenado por
confiança decrescente) em que cada instância positiva aparece:

| Algoritmo        | Ranks das instâncias positivas |
|------------------|--------------------------------|
| Algorithm A      | 1, 5, 8, 15, 20                |
| Algorithm B      | 3, 7, 11, 13, 15               |
| Random Algorithm | 17, 36, 45, 59, 66             |
| Perfect Oracle   | 1, 2, 3, 4, 5                  |

**Resolução:**

Com 5 positivas e 95 negativas, ao cortar o ranking na posição $r$ em que aparece a $k$-ésima positiva:

$$
\begin{aligned}
TP &= k, \qquad FP = r - k, \qquad FN = 5 - k, \qquad TN = 95 - FP \\
TPR &= \frac{k}{5}, \qquad FPR = \frac{r - k}{95}
\end{aligned}
$$

Algoritmo A (ranks 1, 5, 8, 15, 20):

| Amostra (k-ésima positiva) | TP | FP | TN | FN | FPR   | TPR  |
|----------------------------|----|----|----|----|-------|------|
| 1                          | 1  | 0  | 95 | 4  | 0,0%  | 20%  |
| 2                          | 2  | 3  | 92 | 3  | 3,1%  | 40%  |
| 3                          | 3  | 5  | 90 | 2  | 5,3%  | 60%  |
| 4                          | 4  | 11 | 84 | 1  | 11,6% | 80%  |
| 5                          | 5  | 15 | 80 | 0  | 15,8% | 100% |

Algoritmo B (ranks 3, 7, 11, 13, 15), aplicando a mesma fórmula:

| Amostra (k-ésima positiva) | TP | FP | TN | FN | FPR   | TPR  |
|----------------------------|----|----|----|----|-------|------|
| 1                          | 1  | 2  | 93 | 4  | 2,1%  | 20%  |
| 2                          | 2  | 5  | 90 | 3  | 5,3%  | 40%  |
| 3                          | 3  | 8  | 87 | 2  | 8,4%  | 60%  |
| 4                          | 4  | 9  | 86 | 1  | 9,5%  | 80%  |
| 5                          | 5  | 10 | 85 | 0  | 10,5% | 100% |

Random Algorithm (ranks 17, 36, 45, 59, 66), com $FP = 16, 34, 42, 55, 61$:

| Amostra (k-ésima positiva) | TP | FP | TN | FN | FPR   | TPR  |
|----------------------------|----|----|----|----|-------|------|
| 1                          | 1  | 16 | 79 | 4  | 16,8% | 20%  |
| 2                          | 2  | 34 | 61 | 3  | 35,8% | 40%  |
| 3                          | 3  | 42 | 53 | 2  | 44,2% | 60%  |
| 4                          | 4  | 55 | 40 | 1  | 57,9% | 80%  |
| 5                          | 5  | 61 | 34 | 0  | 64,2% | 100% |

Perfect Oracle (ranks 1, 2, 3, 4, 5): todas as positivas vêm antes de qualquer negativa, logo $FP = 0$ em todos os
cortes: FPR $= 0{,}0\%$ enquanto a TPR sobe 20% → 40% → 60% → 80% → 100%; a curva ROC sobe verticalmente pelo eixo $y$
até (0, 1) e segue até (1, 1).

Resumo comparativo (FPR/TPR por rank):

| Alg. A (rank) | 1    | 5    | 8    | 15    | 20    |
|---------------|------|------|------|-------|-------|
| FPR           | 0,0% | 3,1% | 5,3% | 11,6% | 15,8% |
| TPR           | 20%  | 40%  | 60%  | 80%   | 100%  |

| Alg. B (rank) | 3    | 7    | 11   | 13   | 15    |
|---------------|------|------|------|------|-------|
| FPR           | 2,1% | 5,3% | 8,4% | 9,5% | 10,5% |
| TPR           | 20%  | 40%  | 60%  | 80%  | 100%  |

| Random (rank) | 17    | 36    | 45    | 59    | 66    |
|---------------|-------|-------|-------|-------|-------|
| FPR           | 16,8% | 35,8% | 44,2% | 57,9% | 64,2% |
| TPR           | 20%   | 40%   | 60%   | 80%   | 100%  |

*Figura: (a) curvas ROC: o Perfect Oracle é o degrau ideal colado ao eixo $y$; A começa melhor (atinge 20% de TPR com
FPR 0), mas B alcança TPR alta com FPR menor no trecho final (100% de TPR com FPR 10,5% vs. 15,8% de A); o Random fica
próximo da diagonal. (b) curvas Precision-Recall dos mesmos algoritmos.*

Entre A e B é difícil identificar o melhor apenas olhando as curvas, o que motiva resumos numéricos como a AUC (no
exemplo da seção de AUC, A e B empatam na ROC com 0.61, mas A vence na Precision-Recall com 0.62 contra 0.53).

---

## Bibliografia

- Jiawei Han, Micheline Kamber & Jian Pei. *Data Mining - Concepts and Techniques*. Morgan Kaufmann, 2012.
- Ian Witten & Eibe Frank. *Data Mining - Practical Machine Learning Tools and Techniques*. Elsevier, 2005.
- Charu Aggarwal. *Data Mining - The Textbook*. Springer, 2015.
- Mohammed J. Zaki & Wagner Meira Jr. *Data Mining and Analysis - Fundamental Concepts and Algorithms*. Cambridge
  University Press, 2014.
- Max Bramer. *Principles of Data Mining*. Springer, 2016.
