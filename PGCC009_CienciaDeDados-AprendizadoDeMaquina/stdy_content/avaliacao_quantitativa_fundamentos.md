# Avaliação quantitativa: fundamentos

> Como e por que avaliar classificadores de forma rigorosa: aspectos
> experimentais e critérios de avaliação, a tabela de confusão e as medidas
> derivadas dela para predição categórica, e as medidas de erro para
> predição numérica.

## Introdução

A avaliação de um classificador não é um detalhe burocrático do processo de
mineração de dados; é o que garante que as conclusões tiradas sobre um
modelo sejam confiáveis. Um processo de avaliação mal desenhado pode levar a
duas armadilhas simétricas: *subestimar* a real capacidade do classificador
(por exemplo, testando-o em condições artificialmente difíceis) ou
*superestimar* sua eficácia (por exemplo, avaliando-o sobre os mesmos dados
usados no treino).

Avaliar classificadores serve a vários propósitos práticos:

- Estimar eficácia: saber o quão bem o modelo generaliza para dados
  novos.
- Ajustar parâmetros (*tuning*): comparar configurações do mesmo
  algoritmo para escolher a melhor.
- Comparar diferentes classificadores: contrastar algoritmos distintos
  sobre o mesmo problema.
- Selecionar entre opções de classificadores o mais adequado para um
  dado conjunto de dados ou aplicação.
- Fundamentar critérios de decisão em contextos coletivos, como a
  seleção de modelos para uso em comitês, bancas ou assembleias técnicas.

## Aspectos experimentais da avaliação

A avaliação de um classificador combina dois eixos complementares:

- **Aspectos metodológicos**: como o experimento é desenhado.
    - *Construção do dataset*: qualidade, representatividade e tamanho dos
      dados usados.
    - *Particionamento treino-teste*: como dividir os dados entre a parte
      usada para treinar o modelo e a parte usada para testá-lo; o
      classificador nunca deve ser avaliado sobre exemplos que já viu no
      treino, sob pena de resultados otimistas demais.
    - *Impacto*: um particionamento inadequado leva à subestimação (dados
      de teste "mais difíceis" que o padrão real) ou superestimação
      (vazamento de informação do treino para o teste) do desempenho real do
      classificador.
- **Aspectos quantitativos**: como o desempenho é medido.
    - *Definição de qualidade do classificador via valor numérico*: a
      necessidade de traduzir "o classificador é bom" em uma métrica objetiva.
    - *Estimativa de erro para predições numéricas*: métricas análogas quando
      a saída do modelo é um valor contínuo (regressão) e não uma classe.
    - *Impacto*: a escolha da métrica errada leva a conclusões equivocadas
      sobre qual modelo é realmente melhor.

*Figura: um dataset é dividido em um bloco de Treino e um bloco de
Teste, com uma seta de interrogação indicando a pergunta central desta
etapa metodológica: que proporção e que critério usar para particionar os
dados.*

## Critérios de avaliação de classificadores

Além da eficácia (o foco quantitativo central deste documento), a literatura considera
outros critérios ao avaliar e escolher um classificador:

| Critério               | O que mede                                                                | Como avaliar                                                                                 |
|------------------------|---------------------------------------------------------------------------|----------------------------------------------------------------------------------------------|
| Robustez               | Tolerância a dados ausentes ou ruidosos                                   | Datasets com múltiplos níveis desses problemas                                               |
| Eficiência             | Custo computacional para gerar e usar o classificador                     | Tempo/recursos de treino e de inferência                                                     |
| Escalabilidade         | Eficiência em construir o classificador para grandes quantidades de dados | Datasets com quantidades crescentes de dados                                                 |
| Interpretabilidade     | Clareza do modelo e da informação que ele fornece                         | Análise qualitativa; em geral, quanto mais complexo o modelo, mais difícil sua interpretação |
| Eficácia               | Taxa de sucesso do classificador                                          | Medidas quantitativas (foco central deste documento)                                         |

Sobre a eficácia especificamente, vários termos da literatura remetem à
mesma ideia central de "qualidade", cada um formalizando um aspecto
distinto de "acertar" (precisados nas seções seguintes): acurácia, taxa de
acerto, taxa de sucesso, probabilidade de acerto, taxa de erro, precisão,
sensibilidade, especificidade.

Há um *trade-off* recorrente entre interpretabilidade e desempenho bruto:
modelos mais complexos (por exemplo, *ensembles* profundos) costumam
superar modelos simples (por exemplo, uma árvore rasa) em eficácia, mas à
custa de serem mais difíceis de explicar.

## Quantificação de eficácia

A pergunta orientadora desta parte é: *como quantificar erros e acertos de
um classificador?* A resposta depende do tipo de resposta que o
classificador produz:

- Rótulo, etiqueta ou classe (predição categórica):
    - a avaliação compara a predição com o rótulo real do item, chamado de
      *ground-truth*;
    - o classificador pode fornecer, em vez de (ou além de) uma única classe,
      um valor de escore (confiança) para cada classe possível;
    - por convenção, quanto mais alto o escore, maior a confiança de que o
      item pertence àquela classe; isso possibilita análises mais refinadas
      do que a simples comparação de rótulos (por exemplo, ranquear itens por
      confiança, como em curvas ROC/PR).
- Valor numérico (predição numérica / regressão):
    - a avaliação é baseada na diferença entre o valor predito e o valor
      real;
    - o objetivo geral é minimizar essa diferença.

Essa distinção organiza o restante deste texto em dois grandes blocos: predição
categórica (rótulos) e predição numérica (regressão).

---

## Predição categórica: a tabela de confusão

A pergunta central aqui é *quão bem o classificador identifica as classes?*
O instrumento fundamental para responder é a **tabela de confusão**
(*confusion matrix*), que cruza a classe predita com a classe real.

### Caso binário

Para um problema com duas classes (positiva $c_1$ e negativa $c_2$), a
tabela de confusão tem a forma:

| Predita \ Real       | Positive ($c_1$)        | Negative ($c_2$)        |
|----------------------|-------------------------|-------------------------|
| Positive ($c_1$)     | *True Positive* ($TP$)  | *False Positive* ($FP$) |
| Negative ($c_2$)     | *False Negative* ($FN$) | *True Negative* ($TN$)  |

Com a seguinte leitura:

- $TP$: número de itens positivos corretamente classificados como
  positivos.
- $FP$: número de itens negativos incorretamente classificados como
  positivos (falso alarme).
- $TN$: número de itens negativos corretamente classificados como
  negativos.
- $FN$: número de itens positivos incorretamente classificados como
  negativos (uma detecção perdida).

*Figura: dois diagramas de círculos ilustram a classe de interesse
$A$ (bolinhas laranja) contra a classe complementar $X$ (bolinhas verdes).
Itens $A$ dentro do círculo predito como $A$ e itens $X$ dentro do círculo
predito como $X$ representam acertos; um item $X$ que cai no grupo predito
como $A$ é destacado com a pergunta "FP?" para ilustrar visualmente onde um
falso positivo aparece na matriz.*

### Exemplo 1: classificação binária

Problema: dado o perfil do usuário, indicar se é provável ou não que ele
compre um computador (classes `buys_computer = yes` / `buys_computer =
no`).

| Classe correta \ Predita  | `buys_computer = yes` | `buys_computer = no` | Total |
|---------------------------|-----------------------|----------------------|-------|
| `buys_computer = yes`     | 6954                  | 46                   | 7000  |
| `buys_computer = no`      | 412                   | 2588                 | 3000  |
| Total                     | 7366                  | 2634                 | 10000 |

- Os valores na diagonal principal (6954 e 2588) são os acertos.
- Os valores fora da diagonal (46 e 412) são os erros: 46 clientes
  que comprariam foram classificados como "não" ($FN$), e 412 que não
  comprariam foram classificados como "sim" ($FP$).

### Exemplo 2: tabela de confusão multiclasse

O mesmo princípio se generaliza para $k > 2$ classes. Exemplo com o
dataset *Iris* (três espécies: *Iris setosa*, *Iris versicolor*, *Iris
virginica*, descritas por atributos como comprimento/largura de sépala e
pétala):

| Predita \ Real              | Iris-setosa ($c_1$) | Iris-versicolor ($c_2$) | Iris-virginica ($c_3$) | Total      |
|-----------------------------|---------------------|-------------------------|------------------------|------------|
| Iris-setosa ($c_1$)         | 10                  | 0                       | 0                      | $m_1 = 10$ |
| Iris-versicolor ($c_2$)     | 0                   | 7                       | 5                      | $m_2 = 12$ |
| Iris-virginica ($c_3$)      | 0                   | 3                       | 5                      | $m_3 = 8$  |
| Total                       | $n_1 = 10$          | $n_2 = 10$              | $n_3 = 10$             | $n = 30$   |

Neste exemplo, a diagonal ($10, 7, 5$) mostra os acertos por classe. A
espécie *Iris-setosa* é perfeitamente separada (10 acertos, 0 erros),
enquanto *Iris-versicolor* e *Iris-virginica* se confundem parcialmente
entre si (5 versicolores classificadas como virginica e 3 virginicas
classificadas como versicolor), padrão típico quando duas classes têm
fronteiras de decisão próximas no espaço de atributos.

### Tabela de confusão ideal

Generalizando para $k$ classes, a **tabela de confusão ideal** (de um
classificador perfeito) tem toda a massa concentrada na diagonal e zero em
qualquer outra célula:

| Real \ Predita | $c_1$ | $c_2$ | $c_3$ | $c_4$ | $c_5$ | $c_6$ |
|----------------|-------|-------|-------|-------|-------|-------|
| $c_1$          | $A$   | 0     | 0     | 0     | 0     | 0     |
| $c_2$          | 0     | $B$   | 0     | 0     | 0     | 0     |
| $c_3$          | 0     | 0     | $C$   | 0     | 0     | 0     |
| $c_4$          | 0     | 0     | 0     | $D$   | 0     | 0     |
| $c_5$          | 0     | 0     | 0     | 0     | $E$   | 0     |
| $c_6$          | 0     | 0     | 0     | 0     | 0     | $F$   |

Quanto mais próxima a tabela real dessa forma diagonal, melhor o
classificador. Na prática, para problemas com muitas classes, uma tabela de
confusão bruta (como em um reconhecedor de letras A-Z com
26 classes) fica difícil de ler em forma numérica; por isso é comum
visualizá-la como **mapa de calor** (*heatmap*), onde a intensidade da cor
de cada célula é proporcional à contagem, tornando a diagonal (ou seus
desvios) visualmente evidente mesmo com muitas classes.

## Medidas de avaliação (predição categórica)

A partir dos quatro contadores da tabela de confusão binária ($TP$, $FP$,
$TN$, $FN$, com $P = TP + FN$ o total de positivos reais e $N = FP + TN$ o
total de negativos reais), definem-se as principais medidas de eficácia:

| Medida                | Também conhecida como                                    | Fórmula                                                                                 |
|-----------------------|----------------------------------------------------------|-----------------------------------------------------------------------------------------|
| *accuracy*            | *recognition rate* (acurácia)                            | $\dfrac{TP + TN}{P + N}$                                                                |
| *error rate*          | *misclassification rate* (taxa de erro)                  | $\dfrac{FP + FN}{P + N}$                                                                |
| *sensitivity*         | *true positive rate*, *recall* (revocação)               | $\dfrac{TP}{P}$                                                                         |
| *specificity*         | *true negative rate* (especificidade)                    | $\dfrac{TN}{N}$                                                                         |
| *precision*           | precisão                                                 | $\dfrac{TP}{TP + FP}$                                                                   |
| $F$, $F_1$, *F-score* | média harmônica de precisão e *recall*                   | $\dfrac{2 \times precision \times recall}{precision + recall}$                          |
| $F_\beta$             | $\beta \ge 0$ pondera a importância relativa de *recall* | $\dfrac{(1+\beta^2) \times precision \times recall}{\beta^2 \times precision + recall}$ |

Alguns pontos sobre essas medidas:

- $accuracy$ e $error\ rate$ são complementares: $error\ rate = 1 -
  accuracy$.
- *Sensitivity* (recall) mede quão bem o classificador encontra os
  positivos reais; *specificity* mede o análogo para os negativos. Em
  datasets desbalanceados, uma acurácia alta pode esconder uma
  sensibilidade péssima para a classe minoritária; por isso precisão,
  *recall* e *specificity* são reportados separadamente.
- *Precision* mede, entre tudo que o classificador chamou de positivo,
  quanto realmente era positivo (o complemento da taxa de falsos
  positivos).
- O $F_1$-*score* equilibra precisão e *recall* numa única métrica, útil
  quando ambos importam igualmente; o $F_\beta$ generaliza esse equilíbrio,
  dando peso $\beta$ vezes maior ao *recall* em relação à precisão (por
  exemplo, $F_2$ prioriza *recall*, $F_{0.5}$ prioriza precisão).

### Acurácia e taxa de erro em detalhe

Reescrevendo a matriz binária com a notação de linhas/colunas
*Actual/Predicted*:

| Classe real \ Predita | yes  | no   | Total |
|-----------------------|------|------|-------|
| yes                   | $TP$ | $FN$ | $P$   |
| no                    | $FP$ | $TN$ | $N$   |
| Total                 | $P'$ | $N'$ | $P+N$ |

As duas medidas mais básicas de eficácia são o percentual de predições
corretas e o seu complemento:

$$accuracy = \frac{TP + TN}{P + N}$$

$$error\ rate = \frac{FP + FN}{P + N} = 1 - accuracy(M)$$

Aplicando ao Exemplo 1 (`buys_computer`):

$$
\begin{aligned}
accuracy &= \frac{6954 + 2588}{10000} = \frac{9542}{10000} = 95{,}42\% \\
error\ rate &= \frac{412 + 46}{10000} = \frac{458}{10000} = 4{,}58\%
\end{aligned}
$$

Também são úteis as taxas de acerto por classe (equivalentes a
*sensitivity*/*specificity* para cada linha), calculadas dividindo a
diagonal pelo total da linha correspondente:

| Classe correta \ Predita | yes  | no   | Total | Acerto na linha         |
|--------------------------|------|------|-------|-------------------------|
| yes                      | 6954 | 46   | 7000  | $6954/7000 = 99{,}34\%$ |
| no                       | 412  | 2588 | 3000  | $2588/3000 = 86{,}27\%$ |
| Total                    | 7366 | 2634 | 10000 | $95{,}42\%$             |

Assim, o classificador acerta 99,34% dos clientes que de fato comprariam
(sensibilidade alta para a classe "yes"), mas apenas 86,27% dos que não
comprariam (especificidade mais baixa), mesmo com uma acurácia global de
95,42%. Esse tipo de decomposição por classe é essencial para não deixar a
acurácia global mascarar um desempenho desigual entre classes.

---

## Avaliação de preditores numéricos

Quando a resposta do classificador é um valor numérico (regressão), a
pergunta muda de "acertou a classe?" para *quão grande foi o erro?* Não há
mais "acerto/erro" binário; há uma distância entre o valor predito $p$ e o
valor real (correto) $a$, e quanto mais próximo do valor real, melhor.
O objetivo de qualquer medida aqui é capturar o grau de erro: quanto
menor, melhor.

Exemplo de dados usado ao longo desta seção (10 instâncias, valor predito
$p$ e valor correto $a$):

| $p$     | 5 | 1 | 1 | 7 | 3 | 3 | 1 | 5  | 2 | 7  |
|---------|---|---|---|---|---|---|---|----|---|----|
| $a$     | 5 | 1 | 8 | 2 | 4 | 3 | 2 | 76 | 1 | 12 |

## Medidas de avaliação numérica

Seja $n$ o número de instâncias, $p_i$ o valor predito e $a_i$ o valor real
da $i$-ésima instância, e $\bar p = \frac{1}{n}\sum_i p_i$,
$\bar a = \frac{1}{n}\sum_i a_i$ as médias das predições e dos valores
reais, respectivamente. As principais medidas são:

$$
\begin{aligned}
MSE \; (\text{erro quadrático médio}) &= \frac{(p_1-a_1)^2 + \cdots + (p_n-a_n)^2}{n} \\[4pt]
RMSE \; (\text{raiz do erro quadrático médio}) &= \sqrt{\frac{(p_1-a_1)^2 + \cdots + (p_n-a_n)^2}{n}} \\[4pt]
MAE \; (\text{erro absoluto médio}) &= \frac{|p_1-a_1| + \cdots + |p_n-a_n|}{n}
\end{aligned}
$$

As versões relativas normalizam o erro pela variabilidade natural dos
valores reais (medida em relação à própria média $\bar a$), o que permite
comparar o erro do classificador com o de um preditor trivial:

$$
\begin{aligned}
RSE \; (\text{erro quadrático relativo}) &= \frac{(p_1-a_1)^2 + \cdots + (p_n-a_n)^2}{(a_1-\bar a)^2 + \cdots + (a_n-\bar a)^2} \\[4pt]
RRSE \; (\text{raiz do erro quadrático relativo}) &= \sqrt{\frac{(p_1-a_1)^2 + \cdots + (p_n-a_n)^2}{(a_1-\bar a)^2 + \cdots + (a_n-\bar a)^2}} \\[4pt]
RAE \; (\text{erro absoluto relativo}) &= \frac{|p_1-a_1| + \cdots + |p_n-a_n|}{|a_1-\bar a| + \cdots + |a_n-\bar a|}
\end{aligned}
$$

Por fim, o **coeficiente de correlação** mede o grau de associação linear
entre predições e valores reais (não é propriamente uma medida de erro,
mas de concordância):

$$
r = \frac{S_{PA}}{\sqrt{S_P \, S_A}}
$$

onde

$$
\begin{aligned}
S_{PA} &= \frac{\sum_i (p_i-\bar p)(a_i-\bar a)}{n-1} \\
S_P &= \frac{\sum_i (p_i-\bar p)^2}{n-1} \\
S_A &= \frac{\sum_i (a_i-\bar a)^2}{n-1}
\end{aligned}
$$

$S_{PA}$ é a covariância amostral entre $p$ e $a$; $S_P$ e $S_A$ são as
variâncias amostrais de $p$ e $a$. Quanto mais próximo de $1$ (ou $-1$),
maior a associação linear (positiva ou negativa) entre predição e valor
real; próximo de $0$ indica ausência de relação linear.

### Interpretação: por que existem tantas variantes de erro

- O **erro quadrático médio** ($MSE$/$RMSE$) eleva cada diferença ao
  quadrado antes de somar. Isso faz com que erros graves (outliers)
  tenham impacto desproporcional na avaliação: um único erro grande pesa
  mais do que vários erros pequenos somados ao quadrado; quanto pior o
  erro individual, maior seu impacto relativo na métrica agregada.
- O **erro absoluto médio** ($MAE$) trata todos os erros com a mesma
  magnitude do erro individual (sem amplificar os maiores), sendo mais
  robusto a *outliers* do que o $MSE$/$RMSE$.
- O **erro relativo** é útil quando o que importa é a proporção do erro
  em relação ao valor real, e não sua magnitude absoluta; usa-se
  percentuais em vez de valores absolutos. Por exemplo:
    - $p_1 = 450$, $a_1 = 500$: o erro relativo é $|450-500|/500 = 10\%$.
    - $p_2 = 1{,}8$, $a_2 = 2$: mesma lógica, erro relativo de $10\%$ (embora
      o erro absoluto seja de apenas $0{,}2$), o que evidencia por que a
      escala do valor real importa na interpretação do erro.
- O **erro quadrático relativo** ($RSE$) compara o erro do classificador
  contra o erro de um classificador padrão (*baseline*) trivial: o
  **ZeroR**, que sempre prediz a categoria mais frequente (classificação)
  ou o valor médio dos dados de treinamento (regressão). Formalmente, o
  denominador do $RSE$ é a soma dos quadrados dos desvios em relação a
  $\bar a$, isto é, o erro que o ZeroR cometeria ao sempre prever a
  média. Um $RSE < 1$ (ou $< 100\%$) indica que o modelo é melhor
  que simplesmente prever a média; $RSE \ge 1$ indica que o modelo não
  supera esse *baseline* trivial. Aqui $\bar a$ é calculado sobre os
  dados de treinamento.

---

## Exercícios

### Questão 1

A tabela a seguir traz 10 instâncias com valor predito
($p$) e valor correto ($a$); calcule o erro absoluto, o erro
quadrático e o erro relativo (no enunciado, coluna "Erro Quadrático
Relativo") para cada instância, e a média de cada coluna:

$(5,5)$, $(1,1)$, $(1,8)$, $(7,2)$, $(3,4)$, $(3,3)$, $(1,2)$, $(5,76)$,
$(2,1)$, $(7,12)$.

**Resolução:**

Apesar de o cabeçalho da terceira coluna mencionar "Erro Quadrático
Relativo" (nome que, na seção teórica, designa a medida *agregada*
$RSE = \sum(p_i-a_i)^2 / \sum(a_i-\bar a)^2$), o cálculo feito linha a
linha é o erro relativo simples $|p_i - a_i| / a_i$, a mesma convenção do
exemplo $p_1=450, a_1=500 \Rightarrow 10\%$ visto na seção de erro. É essa
conta que gera os valores da tabela a seguir; muda só o nome da coluna,
não a fórmula.

Calculando, para cada instância, o erro absoluto $|p_i-a_i|$, o erro
quadrático $(p_i-a_i)^2$ e o erro relativo $|p_i-a_i|/a_i \times 100\%$:

$$
\begin{aligned}
(5,5): \quad &|5-5|=0, \quad (5-5)^2 = 0, \quad 0/5 = 0\% \\
(1,1): \quad &|1-1|=0, \quad (1-1)^2 = 0, \quad 0/1 = 0\% \\
(1,8): \quad &|1-8|=7, \quad (1-8)^2 = 49, \quad 7/8 = 87{,}5\% \\
(7,2): \quad &|7-2|=5, \quad (7-2)^2 = 25, \quad 5/2 = 250\% \\
(3,4): \quad &|3-4|=1, \quad (3-4)^2 = 1, \quad 1/4 = 25\% \\
(3,3): \quad &|3-3|=0, \quad (3-3)^2 = 0, \quad 0/3 = 0\% \\
(1,2): \quad &|1-2|=1, \quad (1-2)^2 = 1, \quad 1/2 = 50\% \\
(5,76): \quad &|5-76|=71, \quad (5-76)^2 = 5041, \quad 71/76 \approx 93{,}4\% \\
(2,1): \quad &|2-1|=1, \quad (2-1)^2 = 1, \quad 1/1 = 100\% \\
(7,12): \quad &|7-12|=5, \quad (7-12)^2 = 25, \quad 5/12 \approx 41{,}6\%
\end{aligned}
$$

Resultado completo:

| $p$ | $a$       | Erro Absoluto | Erro Quadrático | Erro Relativo |
|-----|-----------|---------------|-----------------|---------------|
| 5   | 5         | 0             | 0               | 0             |
| 1   | 1         | 0             | 0               | 0             |
| 1   | 8         | 7             | 49              | 87,5%         |
| 7   | 2         | 5             | 25              | 250%          |
| 3   | 4         | 1             | 1               | 25%           |
| 3   | 3         | 0             | 0               | 0             |
| 1   | 2         | 1             | 1               | 50%           |
| 5   | 76        | 71            | 5041            | 93,4%         |
| 2   | 1         | 1             | 1               | 100%          |
| 7   | 12        | 5             | 25              | 41,6%         |
|     | Média     | 9,1           | 514,3           | 64,7%         |

Conferindo as médias ($n=10$):

$$
\begin{aligned}
\overline{EA} &= \frac{0+0+7+5+1+0+1+71+1+5}{10} = \frac{91}{10} = 9{,}1 \\
\overline{EQ} &= \frac{0+0+49+25+1+0+1+5041+1+25}{10} = \frac{5143}{10} = 514{,}3 \\
\overline{ER} &= \frac{0+0+87{,}5+250+25+0+50+93{,}4+100+41{,}6}{10} = \frac{647{,}5}{10} = 64{,}75\% \approx 64{,}7\%
\end{aligned}
$$

As três médias conferem com a tabela. A linha $(5,76)$ domina o $EQ$
médio (contribui $5041$ dos $5143$ somados, mais de 98% do total), um
exemplo direto de como o erro quadrático enfatiza *outliers*, discutido na
seção teórica de erro. Essa única instância, com erro absoluto de 71, tem
impacto muito mais que proporcional na métrica quadrática em comparação com
seu impacto na média do erro absoluto (onde contribui só 71 dos 91, cerca
de 78%).

---

## Bibliografia

- Jiawei Han, Micheline Kamber & Jian Pei. *Data Mining - Concepts and
  Techniques*. Morgan Kaufmann, 2012.
- Ian Witten & Eibe Frank. *Data Mining - Practical Machine Learning Tools
  and Techniques*. Elsevier, 2005.
- Charu Aggarwal. *Data Mining - The Textbook*. Springer, 2015.
- Mohammed J. Zaki & Wagner Meira Jr. *Data Mining and Analysis -
  Fundamental Concepts and Algorithms*. Cambridge University Press, 2014.
- Max Bramer. *Principles of Data Mining*. Springer, 2016.
