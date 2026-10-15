# Capítulo 6: Inferential Statistics

## Identificação e epígrafe

Patricia Haden. In: Fincher, S. A.; Robins, A. V. (org.). *The Cambridge Handbook of Computing Education Research*. Cambridge University Press, 2019, pp. 133-172.

> a difference at least as large as your observed one

Trecho de 6.3.1.

## Ideia central

Inferir exige explicitar população, hipóteses, pressupostos e incerteza. O valor-p não mede a probabilidade de uma hipótese ser verdadeira, nem a relevância ou a causa de uma diferença.

## Resumo por seção

### 6.1 e 6.2 Introdução e inferência

O capítulo focaliza **testes de significância de hipótese nula (NHST)** como introdução à inferência; não esgota estatística frequentista nem bayesiana. Amostra e população devem ser distinguidas. A população-alvo pode ser finita ou conceitual; não é obrigatoriamente infinita.

### 6.3.1 Lógica

Uma hipótese sobre a população dá uma distribuição de referência aos dados. **H0** costuma expressar ausência de diferença/associação no parâmetro; **H1** expressa alternativa. A pergunta é quão incompatível o resultado é com H0 e os pressupostos. Hipóteses sobre médias populacionais não dizem que todos os indivíduos serão iguais.

### 6.3.2 Procedimento

Escolher hipótese, estatística, distribuição de referência e **alpha** precede interpretar os dados. **Valor-p** é a probabilidade, sob H0 e o modelo, de resultados tão ou mais extremos que o observado. Rejeitar H0 quando p≤alpha não prova H1, e não rejeitar não prova igualdade. Uni/bicaudal depende da alternativa planejada, não da direção que apareceu depois.

### 6.3.3 Erros e poder

**Erro tipo I**: rejeitar H0 verdadeira; **erro tipo II**: não rejeitar H0 falsa. **Poder**=1−beta depende de efeito, amostra, variabilidade, teste e medida. Alpha controla erro tipo I do procedimento sob seus pressupostos, não a probabilidade de que esta decisão específica esteja errada. A redação introdutória do livro às vezes sugere converter 1−p em confiança na alternativa; a correção externa aparece ao final.

### 6.4.1 e 6.4.2 Teste e relato

A escolha depende do desenho, escala, independência, modelo e pergunta. Relatar teste, tamanho amostral, estatística, graus de liberdade, p e resumos evita resultados opacos. Um p impresso como .000 decorre de arredondamento, não de probabilidade exatamente zero; use desigualdade compatível com a precisão. Significância estatística é diferente de tamanho de efeito e importância prática.

### 6.4.3.1 Médias, t e ANOVA

**Teste t independente** compara médias de grupos independentes; **teste t pareado** trabalha com diferenças de pares. **ANOVA** examina efeitos em desenhos com grupos/fatores; o F global não identifica automaticamente quais pares diferem. Pós-testes precisam controle de multiplicidade. Efeito principal agrega níveis do outro fator; **interação** significa que o efeito de um fator depende do outro. Linhas não paralelas sugerem interação, sem exigir cruzamento. Dois fatores dão dois efeitos principais e uma interação; três dão três principais, três interações duplas e uma tripla.

### 6.4.3.2 Intervalos

**Intervalo de confiança** estima um parâmetro com procedimento de cobertura especificada. Complemento externo: 95% é a cobertura em repetidas amostragens do procedimento, não probabilidade posterior de 95% para o parâmetro fixo no intervalo já calculado. Largura informa precisão; a construção depende de pressupostos.

### 6.4.4.1 e 6.4.4.2 Frequências

A **falácia da frequência** compara contagens sem denominadores. Se 90% de um grupo são homens, 80 de 100 lesões serem de homens não demonstra maior risco masculino. **Qui-quadrado** usa frequências observadas/esperadas sob a hipótese apropriada; independência em tabela e aderência a proporções fixadas são desenhos distintos. É preciso conhecer a população exposta, a tabela e as condições do teste.

### 6.4.5 Correlação

O teste pergunta se a correlação populacional é compatível com zero; não prova causalidade e não substitui o gráfico. Escala, outliers e pressupostos importam. Pearson e alternativas baseadas em postos respondem a aspectos diferentes das relações.

### 6.4.6.1-6.4.6.3 Predição

**Regressão linear** expressa Y=a+bX; R² resume variação explicada pelo ajuste, não explicação causal. A equação impressa 11,16+0,86×Math dá 60,18 para 57 e 92,00 para 94. Os resultados 60,12 e 91,9 do texto são compatíveis com coeficientes mais precisos 11,157 e .859, portanto a diferença é de arredondamento; não reproduzir números inconsistentes sem aviso. Há regressão múltipla, logística para resposta categórica e modelos hierárquicos para dados aninhados. Prever novos casos exige examinar generalização, não só ajuste local.

### 6.4.7 Pressupostos

Testes paramétricos assumem modelos específicos; não há uma única exigência de normalidade aplicável a toda variável bruta de todo teste. Independência e propriedades de resíduos/diferenças dependem do procedimento. Não paramétrico não significa sem pressupostos ou universalmente melhor para amostra pequena.

### 6.5.1 Alpha inflado

Muitos testes aumentam a oportunidade de falso alarme. Com dez testes independentes, todas as H0 verdadeiras e alpha .05, P(pelo menos um falso positivo)=1−.95^10≈.4013. **Bonferroni** usa .05/10=.005 por teste para controlar a família; a escolha envolve também poder e a família de perguntas.

### 6.5.2 e 6.5.3 Gaveta e p-hacking

**File drawer** oculta resultados negativos/não significativos; **p-hacking** seleciona análises, casos ou relatos até aparecer significância. Ambos distorcem a evidência acumulada. Planejar e registrar análises e relatar decisões ajuda, sem substituir adequação do estudo.

### 6.5.4 e 6.6 Relato e encerramento

A seção de resultados deve permitir avaliação: N, médias/proporções, dispersão, efeitos, testes e exclusões, inclusive resultados que não confirmam expectativas. Não significância não equivale a ausência de contribuição. O capítulo é introdutório; análises aplicadas requerem mais estudo de cada procedimento.

## Exercícios e questões de estudo

O capítulo não traz exercícios numerados. Códigos: A = atividade proposta no texto; P = pergunta levantada no texto; T = questão de treino (não é do livro).

| Questão | Seções | Resposta |
|---|---|---|
| T6.1: Se p=.172, pode-se afirmar 82,8% de chance de H1? E com alpha .05? | 6.3.2-6.3.3 | Não. 1−p não é probabilidade de H1. Sob a regra planejada p=.172>.05, não rejeitamos H0; isso não prova H0. A evidência deve ser acompanhada de efeito, intervalo, pressupostos e capacidade do desenho. A definição segue a declaração da ASA (ver abaixo). |
| T6.2: Calcule risco de falso positivo em dez testes e correção de Bonferroni. | 6.5.1 | Sob independência e todas as H0 verdadeiras, 1−(1−.05)^10=0,401263≈40,13%; Bonferroni=.05/10=.005. O cálculo não afirma que 40,13% dos resultados publicados são falsos; sua condição probabilística é específica. |
| T6.3: Use expectativas 90/10 e observações 80/20 para calcular qui-quadrado de aderência; mostre uma interação. | 6.4.3.1; 6.4.4 | χ²=(80−90)²/90+(20−10)²/10=100/90+100/10=11,1111, df=1 no exemplo de probabilidades fixadas e nenhuma estimada. Não é automaticamente o teste de uma tabela de independência. A tabela abaixo mostra efeito de feedback +1 nos novatos e +4 nos experientes, portanto interação, mesmo sem cruzar linhas. |

### Interação (T6.3)

Dados fictícios de médias, não resultados do livro.

| Experiência | Sem feedback | Com feedback | Efeito do feedback |
|---|---:|---:|---:|
| Novatos | 2 | 3 | +1 |
| Experientes | 5 | 9 | +4 |

As inclinações diferem sem cruzamento. A significância exigiria dados e variabilidade; não resulta só da inspeção da tabela.

### Correções externas

A [declaração da American Statistical Association](https://www.amstat.org/asa/files/pdfs/p-valuestatement.pdf) distingue valor-p de probabilidade de hipótese, magnitude e importância prática. A conversão de p=.172 em 82,8% de confiança na alternativa não é válida. Alpha de 5% não informa a chance de esta conclusão individual estar errada.

O [NIST](https://www.itl.nist.gov/div898/handbook/eda/section3/eda352.htm) fundamenta a leitura do IC por cobertura repetida (acesso em 14/10/2026). São complementos externos, não afirmações da autora.

## Aprofundamento da saída da ANOVA

Em 6.4.3.1, a redação alterna interpretações de .000 como p<.0001 e p<.001. A impressão .000, sozinha, não permite selecionar livremente esse limite. Também não autoriza a confiança de 99,999% na alternativa. Um efeito principal não significativo pode coexistir com interação importante: agregar níveis pode ocultar diferenças condicionais. Relatar a interação não exige declarar que todas as comparações individuais são significativas.

## Leitura dos slides

O slide 6 diz nada importante aconteceu como decisão de NHST. Isso pode confundir não rejeição com ausência de importância prática: substituir pela conclusão limitada não há evidência suficiente para rejeitar H0 neste teste. A ênfase dos slides na lógica é útil, mas não elimina a necessidade de verificar pressupostos. Fisher e medidas repetidas são apoios citados sem desenvolvimento extenso no capítulo.
