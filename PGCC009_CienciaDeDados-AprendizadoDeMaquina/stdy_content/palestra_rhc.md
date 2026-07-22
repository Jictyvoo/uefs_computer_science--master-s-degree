# Palestra RHC

> Palestra de defesa "Aprendizagem de Máquina para Descoberta de Conhecimento
> no RHC: um estudo sobre o câncer de boca" (discente Murilo Cruz Lopes; orientação
> de Ana Lúcia Lima Marreiros Maia e Rodrigo Tripodi Calumby). O trabalho aplica
> mineração de dados (regras de associação e classificação) sobre os Registros
> Hospitalares de Câncer (RHC) do INCA para caracterizar o óbito por câncer de boca.

## Apresentação do problema

O câncer, segundo o Instituto Nacional de Câncer (INCA), é um conjunto de mais de
100 doenças que têm em comum o crescimento desordenado de células, que invadem
tecidos e órgãos. Por se dividirem rapidamente, essas células tendem a ser muito
agressivas e incontroláveis.

No Brasil o problema tem escala crescente: o INCA estimou aumento para cerca de
625 mil novos casos por ano no triênio 2020-2022.

*Figura 1: gráfico dos cânceres mais frequentes no Brasil em 2020-2022 (estimativa
em milhares de novos casos).*

O câncer de pele lidera com folga, seguido por próstata/mama, cólon/reto,
traqueia/brônquio/pulmão e estômago:

| Localização              | Novos casos (aprox.) |
|--------------------------|----------------------|
| Câncer de pele           | 177.000              |
| Próstata/mama            | 66.000               |
| Cólon/reto               | 41.000               |
| Traqueia/brônquio/pulmão | 30.000               |
| Estômago                 | 21.000               |

### Registro Hospitalar de Câncer (RHC)

Os RHC são fontes hospitalares de dados sobre pacientes com câncer no Brasil. O
**SisRHC** é o sistema responsável pelo tratamento das informações vindas dos RHC e
promove a divulgação dos dados por meio do **IntegradorRHC**.

*Figura 2: fluxo dos RHC e do Integrador.*

Registros Hospitalares de Câncer e a base de dados dos RHC alimentam o Integrador RHC,
que se articula com a coordenação estadual e a coordenação nacional e produz a
divulgação (tabulação de dados brutos) e relatórios. Fonte: INCA.

### Câncer de boca

O câncer de boca é considerado um problema de saúde pública, importância ratificada
pelas altas taxas de incidência e mortalidade. As estimativas para 2020 (Figura 4)
apontam cerca de 377.000 novos casos e 240.000 mortes.

Segundo a IARC, o Brasil tem alta incidência, ocupando o 2º lugar na América Latina.
A doença é fortemente marcada por sexo: a estimativa 2020-2022 (Figura 5) aponta cerca
de 11.200 casos em homens contra 4.010 em mulheres. Entre os cânceres mais comuns em
homens (Figura 6), a cavidade oral aparece com cerca de 5% (atrás de próstata 29,2%,
cólon/reto 9,1%, pulmão 7,9% e estômago 5,9%).

### Determinantes sociais em saúde (DSS)

As condições de vida e de trabalho dos indivíduos estão relacionadas com a situação
de saúde. Entram nesse conceito fatores sociais, econômicos, culturais,
étnico-raciais, psicológicos e comportamentais. A literatura aponta que grande parte
das pessoas acometidas por câncer de boca possui baixos níveis socioeconômicos, o
que torna os DSS uma chave de leitura central para o trabalho.

### Objetivos

- Explorar os registros de câncer de boca do RHC.
- Criar soluções de mineração de dados: regras de associação e classificação.
- Colocar o foco nos registros de óbito.

---

## Trabalhos relacionados

Trabalhos anteriores exploraram bases de dados diversas (taxas de natalidade, Sistema
Central de Leitos, câncer de estômago), aplicando algoritmos como *Apriori*, árvores de
decisão e *K-Means*. A lacuna que este trabalho ocupa é a exploração do câncer de boca
a partir do RHC, ainda pouco investigada.

---

## Workflow

*Figura 7: fluxo de desenvolvimento para extração de conhecimento na base.*

A partir da base de dados RHC, o pipeline se ramifica após o pré-processamento
em duas trilhas:

```text
                        ┌─ One-Hot Encoding ─ Regras de Associação ─ Análise dos Resultados
Base RHC ─ Pré-Proc. ───┤
                        └─ Tratamento de Dados Ausentes ─ Divisão da Base ─ Otimização de
                           Hiperparâmetros ─ Classificação ─ Análise dos Resultados
```

- Trilha das regras de associação: *one-hot encoding* → FP-Growth → análise das
  regras.
- Trilha da classificação: tratamento de valores ausentes → divisão treino/teste →
  otimização de hiperparâmetros → treino/teste dos classificadores → análise.

---

## A base de dados RHC

- É uma base de dados pública que reúne registros de câncer no Brasil.
- Possui um total de 45 atributos, que vão desde informações de escolaridade,
  ocupação profissional, data de consulta, local e data do diagnóstico até informações
  sobre o tumor, por exemplo o TNM (grau/classificador do tumor).
- A base utilizada foi obtida em 07 de novembro de 2019.

### Atributos da base

*Tabela: dicionário dos 45 atributos.*

| Atributo   | Descrição                                                                         |
|------------|-----------------------------------------------------------------------------------|
| ALCOOLIS   | Histórico de consumo de bebida alcoólica                                          |
| ANOPRIDI   | Ano do diagnóstico                                                                |
| ANTRI      | Ano da triagem                                                                    |
| BADIAGSP   | Base mais importante para o diagnóstico do tumor de SP                            |
| BASMAIMP   | Base mais importante para o diagnóstico do tumor                                  |
| CLIATEN    | Clínica do primeiro atendimento (entrada do paciente)                             |
| CLITRAT    | Clínica de início do tratamento                                                   |
| CNES       | Número do CNES do hospital                                                        |
| DATAINITRT | Data do início do primeiro tratamento específico para o tumor, no hospital        |
| DATAOBITO  | Data do óbito                                                                     |
| DATAPRICON | Data da 1ª consulta                                                               |
| DIAGANT    | Diagnóstico e tratamento anteriores                                               |
| DTDIAGNO   | Data do primeiro diagnóstico                                                      |
| DTINITRT   | Ano do início do primeiro tratamento específico para o tumor, no hospital         |
| DTPRICON   | Ano da 1ª consulta                                                                |
| DTTRIAGE   | Data da triagem                                                                   |
| ESTADIAG   | Estadiamento clínico do tumor (TNM) - Grupo                                       |
| ESTADIAM   | Estadiamento clínico do tumor (TNM)                                               |
| ESTADRES   | UF de procedência (residência)                                                    |
| ESTCONJ    | Estado conjugal atual                                                             |
| ESTDFIMT   | Estado da doença ao final do primeiro tratamento no hospital                      |
| EXDIAG     | Exames relevantes para o diagnóstico e planejamento da terapêutica do tumor       |
| HISTFAMC   | Histórico familiar de câncer                                                      |
| IDADE      | Idade calculada pela diferença entre a data da 1ª consulta e a data de nascimento |
| INSTRUC    | Escolaridade                                                                      |
| LATERALI   | Lateralidade do tumor                                                             |
| LOCALNAS   | Local de nascimento                                                               |
| LOCTUDET   | Localização primária (categoria 3d)                                               |
| LOCTUPRI   | Localização primária detalhada (subcategoria 4d)                                  |
| LOCTUPRO   | Localização provável do tumor primário                                            |
| MAISUMTU   | Ocorrência de mais um tumor primário                                              |
| MUUH       | Município da unidade hospitalar                                                   |
| OCUPACAO   | Ocupação principal                                                                |
| ORIENC     | Origem do encaminhamento                                                          |
| OUTROESTA  | Outros estadiamentos clínicos do tumor                                            |
| PRITRATH   | Primeiro tratamento recebido no hospital                                          |
| PROCEDEN   | Código do município de procedência (residência)                                   |
| RACACOR    | Raça/cor                                                                          |
| RZNTR      | Principal razão para a não realização do tratamento antineoplásico no hospital    |
| SEXO       | Sexo                                                                              |
| TABAGISM   | Histórico de consumo de tabaco                                                    |
| TIPOHIST   | Tipo histológico do tumor primário                                                |
| TNM        | TNM                                                                               |
| TPCASO     | Tipo de caso                                                                      |
| UFUH       | UF da unidade hospitalar                                                          |

---

## Pré-processamento

O pré-processamento reuniu cinco etapas: seleção de registros, limpeza, análise
descritiva, seleção/criação de atributos e discretização dos dados.

### Seleção de registros

- A base possuía inicialmente 3.446.425 registros.
- Selecionaram-se os pacientes com câncer na região da boca: 104.635 registros
  (cerca de 3% do total da base).
- Restringindo o tipo histológico (TIPOHIST) aos carcinomas, restaram 84.698
  registros.

### Limpeza

- Remoção de registros com mais de 8 atributos com valores ausentes.
- Remoção de registros com data de óbito inválida (por exemplo `88/88/8888` ou
  `99/99/9999`).
- Remoção do valor "3" na variável SEXO e do valor "Z" em ESTADIAG.
- Base final: 72.039 registros.

### Análise descritiva

*Figura 8: ocorrência por sexo (A) e por idade (B) na base RHC de câncer de boca.*

A base é fortemente desbalanceada em ambas as dimensões:

- Sexo: masculino 55.127 × feminino 16.909.
- Idade: jovens (`<45`) 7.855 × idosos (`>=45`) 64.174.

### Remoção e criação de atributos

Foram removidos 19 atributos, entre eles ANOPRIDI (ano da primeira consulta),
ANTRI (ano da triagem), DATAPRICON (data da primeira consulta), LATERALI
(lateralidade do tumor) e MUUH (município do hospital).

Foram criados novos atributos:

- **óbito**, derivado da data de óbito (rótulo-alvo do estudo).
- **REGIAO**, derivado do UFUH (UF da unidade hospitalar). Na Figura 9, um paciente
  com UFUH `SP` recebe REGIAO `SE`, `RJ` também `SE`, `BA` vira `NE`, e assim por diante.

O atributo PRITRATH (primeiro tratamento recebido) foi particionado em várias
colunas binárias, uma por modalidade de tratamento (Figura 10): CIRURGIA,
RADIOTERAPIA, QUIMIOTERAPIA, HORMONOTERAPIA, TRANSMEDUOSSEA, IMUNOTERAPIA, OUTROS e
SEMINFORMACAO. Por exemplo, o código `234` de um paciente vira `1` nas colunas
CIRURGIA, RADIOTERAPIA e QUIMIOTERAPIA e `0` nas demais.

### Discretização dos dados

A IDADE foi discretizada em faixas, em número diferente conforme a tarefa:

- 5 intervalos para as regras de associação.
- 10 intervalos para a classificação.

Um exemplo de partição em faixas (limites em anos):
$[0, 50], [50, 56], [56, 63], [63, 72], [72, 115]$.

### One-hot encoding

Os atributos categóricos foram convertidos por *one-hot encoding*: cada categoria vira
uma coluna binária. Na Figura 11, a coluna TABAGISM com valores `Sim`, `Nunca`,
`Não avaliado` gera as colunas TABAGISM_SIM, TABAGISM_NUNCA e TABAGISM_NAOAVALIADO,
com `1` na categoria correspondente e `0` nas outras.

---

## Regras de associação

A mineração de regras de associação usou o algoritmo FP-Growth, com o óbito
como consequente de interesse. Foram testados dois filtros de suporte/confiança
(Tabela 1):

| Filtro | Suporte mínimo | Confiança mínima | Consequente | Nº de regras |
|--------|----------------|------------------|-------------|--------------|
| 1º     | 1%             | 70%              | Óbito       | 5.076        |
| 2º     | 5%             | 70%              | Óbito       | 217          |

Das 217 regras do segundo filtro, as 10 melhores foram selecionadas por um
profissional da saúde.

*(Lembrete conceitual: o **suporte** de uma regra $A \Rightarrow B$ é a fração de
registros que contêm $A \cup B$; a **confiança** é $\text{sup}(A \cup B) / \text{sup}(A)$,
isto é, a probabilidade de $B$ dado $A$.)*

### Resultados das regras de associação

*Tabela 2: amostra das regras obtidas.*

Todas têm `OBITO=1` como consequente:

| Nº  | Regra (antecedente ⇒ OBITO=1)                                              | Suporte       | Confiança |
|-----|----------------------------------------------------------------------------|---------------|-----------|
| R1  | REGIAO=SE, SEXO=MASC, ESTADIAG=4, TPCASO=SIM(Analítico)                    | 8.068 (11,2%) | 77%       |
| R2  | RACACOR=SEM_INFO, REGIAO=SE, TPCASO=SIM(Analítico), LOCALNAS=SP, SEXO=MASC | 6.844 (9,5%)  | 99%       |
| R3  | INSTRUC=FUNDAMENTALINCOMPLETO, REGIAO=SE, RACACOR=SEM_INFO                 | 5.186 (7,2%)  | 98%       |
| R10 | LOCALNAS=SP, INSTRUC=FUNDAMENTALINCOMPLETO, RACACOR=SEM_INFO               | 3.673 (5,1%)  | 100%      |

De forma geral, as regras associam o óbito a baixo nível de instrução, raça/cor não
informada, sexo masculino e origem hospitalar na região Sudeste. Isso é coerente com
estudos que reportam altas taxas de mortalidade por câncer de boca em populações de
baixo nível socioeconômico.

Leituras adicionais dos padrões encontrados:

- O valor RACA/COR "sem informação" evidencia a falta de preenchimento desse
  campo; trabalhos relacionam as cores preta e parda a níveis socioeconômicos
  precários, de modo que a ausência de dado pode mascarar essa relação.
- A presença do sexo masculino é esperada: segundo estudos, os homens estão mais
  expostos a fatores de risco. Ainda assim, um estudo recente aponta regressão dos
  casos entre homens e aumento entre mulheres.

---

## Classificação

*Figura 12: passos para a classificação.*

A trilha de classificação percorre tratamento de valores ausentes, divisão da base,
otimização de hiperparâmetros e, por fim, treino/teste dos modelos.

### Tratamento de valores ausentes

Para preencher os valores ausentes foram comparadas técnicas de imputação:

- KNN com $k = 1, 3, 5$.
- Imputação pelo valor mais frequente.
- Em seguida, one-hot encoding.

Nas Figuras 13 e 14, cada estratégia de imputação (knn-1, knn-3, knn-5, mais
frequente e one-hot) gera uma versão distinta da base, que segue independentemente
para a otimização de hiperparâmetros, a classificação e a análise dos resultados.
Assim é possível comparar qual imputação produz o melhor desempenho.

### Divisão da base de dados

*Figura 15: divisão da base RHC em treino e teste, balanceada por classe.*

- Base de treino: 26.501 registros de óbito + 26.501 registros de não óbito =
  53.002 registros.
- Base de teste: 3.000 de óbito + 3.000 de não óbito = 6.000 registros.

A divisão balanceada (mesmo número de óbitos e não óbitos) evita que o desbalanceamento
natural da base enviese os modelos.

### Otimização de hiperparâmetros

- Algoritmos usados: Árvore de Decisão, Random Forest e XGBoost.
- Aplicação de *grid search* para encontrar os melhores conjuntos de
  hiperparâmetros.
- Validação cruzada com 5 *folds* (*cross-validation*). A Figura 16 mostra
  árvores de decisão com profundidades diferentes; na Figura 17, a cada iteração
  da validação cruzada de 5 *folds* um *fold* diferente é usado como teste e os
  demais como treino.

### Medidas avaliadas

As métricas de avaliação foram AUC ROC, F1 e Recall (e, na comparação
final, também Precisão e Acurácia). Definições, com $TP$, $FP$, $TN$, $FN$ os
verdadeiros/falsos positivos e negativos:

$$
\begin{aligned}
\text{Precisão} &= \frac{TP}{TP + FP} \\
\text{Recall} &= \frac{TP}{TP + FN} \\
F_1 &= \frac{2 \cdot \text{Precisão} \cdot \text{Recall}}{\text{Precisão} + \text{Recall}}
\end{aligned}
$$

A **AUC ROC** é a área sob a curva ROC (taxa de verdadeiros positivos × taxa de falsos
positivos), medindo a capacidade de separação entre as classes.

### Grid search por algoritmo

Espaços de busca de hiperparâmetros e valores escolhidos:

Árvore de Decisão (Tabela 3):

| Criterion | Max depth           | Min samples split                      |
|-----------|---------------------|----------------------------------------|
| gini      | 2; 10-100, passo 10 | 100-1000, passo 100; 700-940, passo 20 |

Melhor conjunto: *criterion* `gini`, *max depth* `10`, *min samples split* `840`.

Random Forest (Tabela 4):

| Criterion | Max depth       | Min samples split                                                     | N estimators                           |
|-----------|-----------------|-----------------------------------------------------------------------|----------------------------------------|
| gini      | 20; 40; 80; 120 | 2-8, passo 2; 10-90, passo 10; 100-200, passo 20; 100-1000, passo 100 | 2; 10-90, passo 10; 100-900, passo 100 |

Melhor conjunto: *criterion* `gini`, *max depth* `20`, *min samples split* `2`,
*n estimators* `70`.

XGBoost (Tabela 5):

| Gamma         | Learning rate    | Max depth               | Min child weight | N estimators             |
|---------------|------------------|-------------------------|------------------|--------------------------|
| 0,2; 0,4; 0,6 | 0,1; 0,01; 0,001 | 10; 20; 30; 40; 80; 120 | 1; 2; 3          | 2; 4; 8; 20-80, passo 20 |

Melhor conjunto: *gamma* `0,4`, *learning rate* `0,01`, *max depth* `10`,
*min child weight* `1`, *n estimators* `600`.

### Resultado do grid search entre imputações

*Tabela 6: AUC ROC por técnica de tratamento de valores ausentes.*

| Algoritmo         | One-Hot    | Mais Frequente | knn-1  | knn-3  | knn-5  |
|-------------------|------------|----------------|--------|--------|--------|
| Árvore de Decisão | 78,59%     | 74,71%         | 72,97% | 72,84% | 73,31% |
| Random Forest     | 79,0%      | 78,08%         | 77,00% | 76,9%  | 77,21% |
| XGBoost           | 78,91%     | 78,48%         | 77,74% | 77,54% | 77,72% |

O one-hot encoding apresentou o melhor resultado no grid search para todos os
algoritmos e foi a estratégia de imputação/codificação adotada.

### Classificação final

Com os melhores parâmetros encontrados, os classificadores foram treinados na base de
treinamento e testados na base de teste. Além de Árvore de Decisão, Random Forest e
XGBoost, incluiu-se o Naive Bayes. As medidas avaliadas foram Precisão, Recall,
F1, Acurácia e AUC.

*Tabela: desempenho dos classificadores na base de teste.*

| Algoritmo         | Precisão   | Recall     | F1         | Acurácia   | AUC ROC    |
|-------------------|------------|------------|------------|------------|------------|
| Árvore de Decisão | 89,61%     | 66,67%     | 76,45%     | 79,47%     | 79,47%     |
| Random Forest     | 88,31%     | 70,00%     | 78,10%     | 80,37%     | 80,37%     |
| XGBoost           | 87,73%     | 69,37%     | 77,48%     | 79,83%     | 79,83%     |
| Naive Bayes       | 70,10%     | 79,80%     | 74,64%     | 72,88%     | 72,88%     |

Leitura por métrica:

- Maior precisão: Árvore de Decisão (89,61%). Erra pouco ao prever óbito, mas
  deixa passar muitos óbitos reais.
- Maior recall: Naive Bayes (79,80%). Captura mais óbitos reais, à custa de mais
  falsos positivos.
- Melhor no geral (F1, acurácia e AUC): Random Forest, o classificador
  escolhido como melhor equilíbrio.

As matrizes de confusão na base de teste (6.000 registros; classe positiva = óbito)
detalham esse comportamento:

Árvore de Decisão (Tabelas 9 e 13):

| Classe real \ predita | Não óbito | Óbito |
|-----------------------|-----------|-------|
| Não óbito             | 2768      | 232   |
| Óbito                 | 1000      | 2000  |

Precisão do óbito $= 2000 / (2000 + 232) = 2000/2232 \approx 89,6\%$; recall
$= 2000/3000 \approx 66,7\%$.

Naive Bayes (Tabelas 10 e 12):

| Classe real \ predita | Não óbito | Óbito |
|-----------------------|-----------|-------|
| Não óbito             | 1979      | 1021  |
| Óbito                 | 606       | 2394  |

Precisão do óbito $= 2394/3415 \approx 70,1\%$; recall $= 2394/3000 \approx 79,8\%$.

Random Forest (Tabela 15):

| Classe real \ predita | Não óbito | Óbito |
|-----------------------|-----------|-------|
| Não óbito             | 2722      | 278   |
| Óbito                 | 900       | 2100  |

Acertos totais $= 2722 + 2100 = 4822$ de 6.000, o que corresponde à acurácia de
$\approx 80,37\%$, a melhor entre os modelos.

---

## Conclusão

- As regras de associação capturam o fato de que muitos óbitos não têm registro da
  raça/cor do paciente e concentram-se em sexo masculino, baixa escolaridade
  e unidade hospitalar na região Sudeste.
- Há alta confiança na associação entre os determinantes sociais e o óbito.
- A predominância de população de baixa escolaridade expõe um problema
  socioeconômico, informação que pode auxiliar na formulação de políticas
  públicas.

Sobre a escolha do classificador (Figura 18, fluxograma de decisão), a resposta à
pergunta "qual modelo usar?" depende do objetivo clínico da predição:

- Se o custo maior é o de falsos positivos, favorece-se a Árvore de Decisão
  (alta precisão).
- Se o custo maior é o de falsos negativos (deixar de identificar um óbito),
  favorece-se o Naive Bayes (alto recall).
- Como melhor classificador geral, a escolha é o Random Forest.

Um uso clínico real, portanto, precisa avaliar o objetivo da predição antes de fixar
o modelo.

Mensagens finais do trabalho:

- Demonstrou-se a eficácia da mineração de dados para analisar grandes bases.
- Os resultados podem auxiliar a tomada de decisão em saúde.
- Trabalhos futuros: aplicar outros algoritmos (por exemplo *deep learning*) e explorar
  outros tipos de câncer.
