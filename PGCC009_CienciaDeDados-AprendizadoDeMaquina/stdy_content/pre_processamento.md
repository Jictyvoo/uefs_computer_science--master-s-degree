# Pré-processamento de dados

> Panorama do pré-processamento em mineração de dados: por que dados de baixa
> qualidade produzem mineração de baixa qualidade, e como as quatro grandes
> famílias de técnicas (limpeza, integração, redução e transformação)
> atacam ruído, valores ausentes, redundância, alta dimensionalidade e
> diferenças de escala entre atributos.

## Introdução e motivação

Dados reais raramente chegam prontos para a mineração. Os desafios típicos
enfrentados antes de qualquer algoritmo de aprendizado são:

- Dados de múltiplas fontes e fontes heterogêneas (formatos, esquemas
  e convenções diferentes entre sistemas de origem);
- Dados ruidosos (erros, valores distorcidos, variações indesejadas);
- Dados ausentes (campos vazios ou nunca coletados);
- Dados inconsistentes (valores que se contradizem entre registros ou
  fontes);
- Dados indisponíveis (informação que simplesmente não existe na base).

Dados de baixa qualidade levam a mineração de baixa qualidade. A pergunta
central é, portanto: *como os dados podem ser pré-processados para melhorar
sua qualidade e, consequentemente, os resultados da mineração?*

*Figura: fluxo "Input 1..3 → Data Processing → Output 1..3", ilustrando o
pré-processamento como etapa intermediária obrigatória entre a coleta bruta
e a análise/mineração.*

### Dimensões da qualidade de dados

Antes de tratar os dados, é preciso saber o que significa "qualidade" nesse
contexto. As dimensões normalmente avaliadas são:

- **Acurácia**: o quanto o valor registrado reflete a realidade;
- **Completude**: ausência de lacunas nos registros;
- **Consistência**: ausência de contradições entre atributos/fontes;
- **Temporalidade/Sazonalidade**: o quão atual e representativo do período
  o dado é;
- **Confiabilidade pelos usuários**: grau de confiança que os consumidores
  do dado depositam nele;
- **Interpretabilidade pelos usuários**: facilidade de entender o
  significado do dado sem ambiguidade.

### Panorama dos tipos de pré-processamento

O pré-processamento é tradicionalmente dividido em quatro grandes famílias,
cada uma endereçando um conjunto específico de problemas:

| Tipo              | Subtarefas                                                                                                          | Objetivo                                              |
|-------------------|---------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------|
| Limpeza           | Remoção de ruído; correção de inconsistências                                                                       | Elevar acurácia e consistência                        |
| Integração        | Combinação de dados de múltiplas fontes                                                                             | Unificar esquemas e eliminar duplicidade              |
| Redução           | Agregação/compressão; eliminação de redundâncias; seleção e amostragem; agrupamento; numerosidade; dimensionalidade | Reduzir volume mantendo qualidade                     |
| Transformação     | Padronização; normalização; conversão (tipo de atributo, hierarquização, granularidade)                             | Tornar atributos comparáveis e adequados ao algoritmo |

Cada família tem desafios próprios, detalhados nas seções seguintes:

- Limpeza: ausência de informação, enviesamento por *outliers*, e o fato
  de que dados errados geram desconfiança dos usuários no sistema.
- Integração: formatos de armazenamento distintos, esquemas diferentes,
  abreviações textuais, custo de transmissão/integração e nomenclaturas de
  atributos divergentes, o que pode gerar duplicidade e inconsistências.
- Redução: como realizar a mineração em tempo hábil para grandes bases
  de dados, e como reduzir a quantidade de dados sem prejudicar a qualidade
  dos resultados.
- Transformação: diferenças de escala e domínio entre atributos afetam
  relações de similaridade; atributos com muitos valores distintos
  dificultam a mineração e a interpretação; padrões podem não ser
  capturados por causa da granularidade de análise escolhida.

---

## Origem dos erros nos dados

Antes de escolher uma técnica de tratamento, é preciso entender de onde vêm
os problemas. As causas mais comuns são:

- Ferramenta de coleta inadequada;
- Erros de digitação;
- Erros intencionais (ex.: usuário insere valor falso por não querer
  informar o real);
- Ausência de atualização;
- Dados expirados;
- Falhas de comunicação;
- Integração de fontes (conflitos surgidos ao combinar bases distintas).

---

## Valores ausentes

### Valores ausentes vs. valores não obrigatórios

Nem todo campo vazio é um erro: é preciso distinguir um **valor ausente**
(deveria existir, mas não foi capturado) de um **valor não obrigatório**
(o atributo legitimamente não se aplica àquele objeto).

A **validação de dados** ajuda a evitar ausências indevidas em tempo de
entrada, por meio de mecanismos como:

- restrições de obrigatoriedade no formulário/schema (campo marcado com
  `*`, indicando preenchimento obrigatório);
- restrição `NOT NULL` no esquema do banco de dados.

Ainda assim, alguns registros permanecem completos mesmo com valores
ausentes, porque o valor pode simplesmente não existir no momento da
entrada dos dados (ex.: pessoa solteira não tem cônjuge a preencher).
Exemplo:

| ID  | NOME              | EST_CIVIL | CONJUGE | DATA_NASC  | ALTURA |
|-----|-------------------|-----------|---------|------------|--------|
| 101 | Fulano de Tal     | Casado    | 103     | 31/10/1985 | 1,79   |
| 102 | Beltrano da Silva | Solteiro  | `NULL`  | `NULL`     | `NULL` |
| 103 | Amélia de Tal     | Casada    | 101     | 28/02/1987 | 1,67   |

Aqui `CONJUGE`, `DATA_NASC` e `ALTURA` do registro 102 são ausências
*coerentes* com o estado "Solteiro": o valor não se aplica, e não houve
erro de coleta. Ficam duas perguntas: *quais outros problemas
existem?* e *como tratar os valores efetivamente ausentes?*

### Tratamento de valores ausentes

Uma vez identificados os valores realmente ausentes (não apenas não
obrigatórios), há várias estratégias de tratamento, cada uma com
vantagens e riscos:

1. Ignorar o objeto: descartar o registro que contém o valor ausente.
    - *Impactos*: a parte dos valores presentes é descartada e poderia
      conter informações úteis; pode ter impacto significativo em bases de
      dados muito pequenas.
    - Critérios de nível de incompletude (ex.: percentual de atributos
      ausentes no registro) podem orientar a decisão de eliminar ou não o
      objeto.
2. Preenchimento manual: um especialista define o valor.
    - Inviável em larga escala;
    - Os valores escolhidos podem não ser bem fundamentados (viés do
      especialista).
3. Uso de valor constante (ex.: "Desconhecido", $-1$, $0$).
    - Pode gerar enviesamento;
    - Se usado em muitos objetos, insere um padrão artificial que pode
      ser descoberto (e mal-interpretado como um padrão real) pelos
      métodos de mineração.
4. Medida de tendência central: substituir pela média ou mediana.
    - Da base inteira, ou
    - Apenas dos objetos da mesma classe (mais preciso quando o atributo
      varia por classe).
5. Classificador preditivo: treinar um modelo (regressão, árvore de
   decisão, classificador Bayesiano etc.) para prever o valor ausente a
   partir dos demais atributos.
    - Tende a dar melhores resultados por considerar as demais informações
      da amostra, aumentando a chance de escolher o valor correto.

---

## Ruído e dados ruidosos

**Ruído** é definido como erro (aleatório), *outlier*, variação indesejada
ou qualquer perturbação que torna a mineração mais difícil. Um *outlier*
pode ser ruído genuíno ou um evento raro porém legítimo; separar os dois
faz parte do trabalho de limpeza.

*Figura: série temporal ruidosa com curva de tendência suavizada
sobreposta, e um gráfico de dispersão com dois grupos de pontos anômalos
circulados em vermelho (candidatos a outlier/duplicata).*

### Tratamento de dados ruidosos

- **Validação com metadados**:
    - verificação de domínio de atributos (valores fora do intervalo
      esperado);
    - análise de dispersão para identificação de problemas;
    - detecção de duplicatas em atributos que deveriam ser únicos;
    - verificação de sequências incompletas (ex.: numeração/IDs faltando);
    - utilização de valores padrão para atributos;
    - suavização: discretização, extração de padrão, filtros, etc.
- **Suavização por regressão**: ajustar uma curva/reta aos dados e usar o
  valor previsto pelo modelo em vez do valor bruto, absorvendo o ruído em
  torno da tendência.
- **Suavização baseada em filtros/transformadas**: aplicar filtros de
  sinal (ex.: passa-baixa) sobre um sinal ruidoso para produzir uma versão
  suavizada, atenuando componentes de alta frequência associadas a ruído.
- **Suavização baseada em hierarquias (nominais)**: valores mais
  específicos podem ser substituídos por valores mais gerais na hierarquia
  do atributo (ex.: "Salvador" → "Bahia" → "Nordeste").
- Discretização: atributos numéricos podem ser convertidos em
  categorias, reduzindo a sensibilidade a pequenas variações/ruído pontual.
- **Eliminação de outliers**:
    - análise descritiva e visualização de dados (boxplot, histograma,
      dispersão);
    - agrupamento (*clustering*) de dados e descoberta de anomalias como
      pontos que não se encaixam bem em nenhum grupo.

---

## Limpeza de dados

A limpeza de dados frequentemente ocorre dentro de um pipeline de
**ETL (Extract, Transform, Load) + Limpeza**, incluindo, por exemplo,
substituição/normalização de *strings* equivalentes:

- `sexo` ← `gênero`
- `domicílio` ← `residência`
- `domicílio` ← `endereço`

Alguns problemas só são descobertos depois da solução de outros: anomalias
podem se tornar visíveis (ou passam a ser removíveis) somente após uma
etapa anterior de conversão, preenchimento de ausentes ou suavização. Por
isso a limpeza é um processo iterativo, feito em mais de uma passada.

---

## Integração de dados

**Integração de dados** é a combinação de dados a partir de múltiplas
fontes em uma visão unificada e consistente. Os principais subproblemas
são:

- **Identificação de entidades**: reconhecer que registros de fontes
  diferentes se referem ao mesmo objeto do mundo real (ex.: `cliente_id`
  em um sistema e `cpf` em outro identificando a mesma pessoa);
- **Resolução de conflitos**:
    - mudança de escala, medida ou codificação (ex.: metros vs. pés,
      `M/F` vs. `1/0`);
    - ambiguidade de atributos (mesmo nome de coluna com semânticas
      diferentes entre fontes, ou nomes diferentes para o mesmo conceito);
- **Duplicação de dados**: o mesmo objeto representado mais de uma vez;
- **Redundância e correlação**: atributos que carregam essencialmente a
  mesma informação (dependência entre variáveis), o que é desperdício de
  espaço e pode distorcer análises que assumem independência entre
  atributos.

*Figura: seis diagramas de dispersão ilustrando tipos de correlação entre
duas variáveis ("strong positive", "weak positive", "strong negative",
"weak negative", "moderate negative" e "no correlation"), usados para
justificar a etapa de análise de redundância/correlação antes da
mineração.*

### Correlação vs. causalidade

Correlação não implica causalidade. Duas séries podem apresentar alta
correlação estatística sem que exista qualquer relação causal entre elas,
por simples coincidência ou por uma variável de confusão em comum. O
exemplo clássico (fonte: `tylervigen.com/spurious-correlations`) é a forte
correlação entre a receita total gerada por fliperamas nos EUA e o número
de doutorados concedidos em Ciência da Computação no mesmo período: as duas
séries crescem juntas ao longo dos anos sem nenhuma relação causal plausível
entre si. Na prática, antes de eliminar um atributo por "redundância" com
base apenas em correlação alta, é preciso avaliar se a relação é
substantiva (tem explicação de domínio) ou espúria.

---

## Redução de dados

Motivação: a mineração de bases de dados muito grandes pode ser inviável em
tempo hábil, e nem sempre é possível (ou desejável) tratar todos os dados
disponíveis de uma vez. As duas tarefas centrais de redução são a
**redução de numerosidade** (menos objetos/amostras) e a **redução de
dimensionalidade** (menos atributos/*features*).

### Redução de numerosidade

Reduz o volume de dados em termos de quantidade de amostras. Dois
grandes grupos de métodos:

- **Métodos paramétricos**: armazenam os parâmetros de um modelo em vez dos
  dados brutos (ex.: regressão, em que só os coeficientes são guardados e os
  dados originais podem ser descartados).
- **Métodos não paramétricos**: histogramas, agrupamento, amostragem e
  agregação, que resumem os dados sem assumir uma forma funcional fixa.

Técnicas de amostragem:

- aleatória sem substituição;
- aleatória com substituição;
- por representante de grupo (um elemento representa o grupo/cluster);
- amostragem estratificada (preserva a proporção de subgrupos/classes).

Métodos estatísticos também podem ser usados para definir o número
mínimo de amostras necessário para manter o erro de estimação dentro de
um intervalo aceitável, evitando amostrar mais do que o necessário.

### Redução de dimensionalidade

Além do volume de linhas, o número de atributos também pode inviabilizar
a mineração. Esse fenômeno é conhecido como **maldição da dimensionalidade**
(*curse of dimensionality*): o espaço de busca cresce exponencialmente
com o número de dimensões, tornando os dados progressivamente mais esparsos
e mais caros de armazenar e processar.

*Figura: comparação entre 1D (4 regiões), 2D (16 regiões) e 3D (64 regiões);
o mesmo número de pontos, distribuído em dimensões crescentes, ocupa cada
vez uma fração menor do espaço total, ilustrando a esparsidade crescente
com a dimensionalidade.*

Os principais desafios de alta dimensionalidade são, portanto,
esparsidade, armazenamento e processamento. A meta da redução
de dimensionalidade é diminuir o volume de atributos mantendo a qualidade
de mineração em nível aceitável (maior eficiência, com eficácia ainda
aceitável). O custo da redução deve ser menor do que o custo de processar
os dados brutos; senão, a redução não compensa.

Intuição geral (sequência de figuras a seguir): dados em um plano
$(x, y)$ com duas classes (marcadores $+$ e $\square$) são inicialmente
separáveis por uma reta de separação inclinada no plano 2D completo.
a) à medida que se restringe a análise a uma projeção sobre o eixo $x$
(descartando a informação de $y$), a reta de separação vai "girando" até
se tornar vertical; b) no limite, quando toda a
informação relevante é condensada no eixo $x$, a fronteira de decisão deixa
de ser uma reta no plano e passa a ser um único ponto de separação na
reta real. Se o atributo $y$ era redundante para a tarefa de
classificação, é possível reduzir de 2 para 1 dimensão sem perda de
poder discriminativo. Essa é a intuição por trás de qualquer técnica de
redução de dimensionalidade bem-sucedida: descartar dimensões que não
carregam informação discriminativa nova.

*Figura: cubo 3D com dois agrupamentos de pontos (vermelhos e azuis)
separados por um plano. É a mesma intuição com uma dimensão a mais: um
hiperplano de separação em 3D pode, em princípio, ser reduzido a uma reta
de separação em 2D se uma das três dimensões for descartável.*

#### Técnicas de redução de dimensionalidade

- **Agregação de atributos** usando conhecimento do domínio: combinar
  atributos correlacionados em um só com significado de negócio (ex.:
  `Largura` × `Altura` → `Área`);
- **Seleção incremental/decremental** de características: construir (ou
  podar) iterativamente o subconjunto de atributos, avaliando o ganho de
  cada inclusão/remoção;
- **Seleção de características supervisionada**: usar o rótulo da classe
  para escolher os atributos mais relevantes (ex.: baseada em ganho de
  informação, correlação com a classe, etc.);
- **Principal Components Analysis (PCA)**: projeta os dados em um novo
  espaço de eixos ortogonais (componentes principais), ordenados por
  variância explicada, permitindo descartar as componentes de menor
  variância com perda mínima de informação.

---

## Transformação de dados

Transformação de dados reescreve os valores dos atributos (sem
necessariamente remover objetos ou colunas) para adequá-los ao algoritmo
de mineração. As subtarefas centrais são:

- **Suavização**: remoção de ruído via suavização, encaixotamento
  (*binning*) ou agrupamento (já vista na seção de dados ruidosos);
- **Inclusão de atributos**: novos atributos são adicionados (derivados dos
  existentes ou de fontes externas) para melhorar a qualidade da
  mineração;
- **Agregação**: mudança de granularidade temporal ou categórica (ex.:
  `Diário` → `Mensal`);
- **Normalização**: mudança de escala, buscando dar peso comparável a
  todos os atributos;
- **Discretização**: conversão de atributos numéricos em intervalos ou
  categorias nominais;
- **Hierarquização**: mudança de nível de um atributo categórico (ex.:
  `Cidade` → `Estado` → `Região`).

### Normalização

A normalização ("dominação entre atributos") existe porque atributos em
escalas muito diferentes distorcem qualquer medida de distância/similaridade.
Considere a tabela de exemplo a seguir:

| Objeto   | Age ($X_1$) | Income ($X_2$) |
|----------|-------------|----------------|
| $x_1$    | 12          | 300            |
| $x_2$    | 14          | 500            |
| $x_3$    | 18          | 1000           |
| $x_4$    | 23          | 2000           |
| $x_5$    | 27          | 3500           |
| $x_6$    | 28          | 4000           |
| $x_7$    | 34          | 4300           |
| $x_8$    | 37          | 6000           |
| $x_9$    | 39          | 2500           |
| $x_{10}$ | 40          | 2700           |

A distância euclidiana entre $x_1$ e $x_2$, calculada nos valores brutos, é:

$$\|\mathbf{x}_1 - \mathbf{x}_2\| = \|(2, 200)^T\| = \sqrt{2^2 + 200^2} = \sqrt{40004} \approx 200{,}01$$

A diferença de idade ($2$ anos) é completamente dominada pela
diferença de renda ($200$), embora ambas possam ser igualmente relevantes
para a tarefa de mineração. Sem normalização, o atributo de maior escala
(`Income`) domina qualquer cálculo de distância, mascarando a contribuição
de `Age`. Daí a necessidade de normalizar antes de aplicar algoritmos
baseados em distância (k-NN, k-means, etc.). A normalização também pode
afetar (positivamente) o processo de convergência de algoritmos de
otimização baseados em gradiente.

#### Min-Max

A normalização **Min-Max** é uma transformação linear que reescala um
atributo $A = v_1, v_2, \dots, v_n$ do intervalo original
$[min_A, max_A]$ para um novo intervalo $[new\_min_A, new\_max_A]$,
preservando o relacionamento (as proporções relativas) entre os valores
originais:

$$v_i' = \frac{v_i - min_A}{max_A - min_A}\,(new\_max_A - new\_min_A) + new\_min_A$$

Quando o novo intervalo desejado é $[0, 1]$, a fórmula se simplifica para:

$$v_i' = \frac{v_i - min_A}{max_A - min_A}$$

Uma limitação: novos valores fora do intervalo original
$[min_A, max_A]$ (ex.: um dado futuro maior que o máximo observado no
treino) produzem $v_i'$ fora de $[0,1]$, podendo gerar erros ou
comportamento inesperado em algoritmos que assumem entradas normalizadas.

Exemplo aplicado (tabela acima, $min_{Age}=12$, $max_{Age}=40$,
$min_{Income}=300$, $max_{Income}=6000$): para $\mathbf{x}_2 = (x_{21},
x_{22}) = (14, 500)$,

$$
\begin{aligned}
x_{21}' &= \frac{14 - 12}{40 - 12} = \frac{2}{28} = 0{,}071
\end{aligned}
$$

Aplicando a mesma fórmula a todos os objetos:

$$Age' = (0;\ 0{,}071;\ 0{,}214;\ 0{,}393;\ 0{,}536;\ 0{,}571;\ 0{,}786;\ 0{,}893;\ 0{,}964;\ 1)$$

$$Income' = (0;\ 0{,}035;\ 0{,}123;\ 0{,}298;\ 0{,}561;\ 0{,}649;\ 0{,}702;\ 1;\ 0{,}386;\ 0{,}421)$$

A distância entre $x_1$ e $x_2$ após a normalização Min-Max cai
drasticamente em relação ao valor bruto ($200{,}01$):

$$
\begin{aligned}
\|\mathbf{x}_1' - \mathbf{x}_2'\| &= \|(0,0)^T - (0{,}071,\ 0{,}035)^T\| \\
&= \|(-0{,}071,\ -0{,}035)^T\| = 0{,}079
\end{aligned}
$$

Agora ambos os atributos contribuem em proporção comparável para a
distância; a diferença de $200$ e a diferença de $2$ deixam de ter pesos
tão desiguais.

#### Z-score (zero-mean)

A normalização por **z-score** reescala um atributo pela sua média e
desvio padrão:

$$v_i' = \frac{v_i - \bar{A}}{\sigma_A}$$

É particularmente útil quando $min_A$ e/ou $max_A$ são desconhecidos (por
exemplo, em fluxo contínuo de dados), e tem uma vantagem estrutural sobre o
Min-Max: evita que outliers dominem o intervalo, já que não depende
diretamente dos extremos, apenas da média e da dispersão típica.

Depois da normalização por z-score, a distribuição resultante tem
média $0{,}0$ e desvio padrão $1{,}0$, com aproximadamente $99{,}7\%$
dos valores caindo no intervalo $[-3, 3]$ (regra empírica de três desvios
padrão para distribuições aproximadamente normais).

Para obter uma versão já mapeada para $[0,1]$ (em vez de $[-3,3]$), usa-se
a transformação:

$$v_i' = \frac{\dfrac{v_i - \bar{A}}{3\,\sigma_A} + 1}{2}$$

que produz, empiricamente, média $0{,}5$ e desvio padrão $\approx
0{,}16$, com $99{,}7\%$ dos valores em $[0, 1]$. Isso é coerente: dividir
um z-score (desvio padrão $1$) por $3$ resulta em desvio padrão $1/3 \approx
0{,}33$, e dividir o resultado por $2$ (após deslocar por $+1$) leva o
desvio padrão a $0{,}33/2 \approx 0{,}16$.

Uma variante mais robusta a outliers substitui $\sigma_A$ pelo **erro
médio absoluto** (desvio médio absoluto, calculado por amostragem):

$$s_A = \frac{1}{n}\Big(|v_1 - \bar{A}| + |v_2 - \bar{A}| + \dots + |v_n - \bar{A}|\Big), \qquad v_i' = \frac{v_i - \bar{A}}{s_A}$$

A diferença é que $s_A$ usa o valor absoluto dos desvios, enquanto
$\sigma_A$ usa desvios ao quadrado. Elevar ao quadrado amplifica
desproporcionalmente a contribuição de outliers, então $s_A$ é menos
sensível a valores extremos do que $\sigma_A$.

Exemplo aplicado (mesma tabela `Age`/`Income`): $\bar{Age} = 27{,}2$,
$\sigma_{Age} = 9{,}77$; $\bar{Income} = 2680$, $\sigma_{Income} =
1726{,}15$.

$$Age' = (-1{,}56;\ -1{,}35;\ -0{,}94;\ -0{,}43;\ -0{,}02;\ 0{,}08;\ 0{,}70;\ 1{,}0;\ 1{,}21;\ 1{,}31)$$

$$Income' = (-1{,}38;\ -1{,}26;\ -0{,}97;\ -0{,}39;\ 0{,}48;\ 0{,}77;\ 0{,}94;\ 1{,}92;\ -0{,}10;\ 0{,}01)$$

$$
\begin{aligned}
\|\mathbf{x}_1' - \mathbf{x}_2'\| &= \|(-1{,}56,\ -1{,}38)^T - (-1{,}35,\ -1{,}26)^T\| \\
&= \|(-0{,}18,\ -0{,}12)^T\| = 0{,}216
\end{aligned}
$$

*(pequenas discrepâncias de arredondamento entre os $z$-scores individuais
e a diferença final vêm do arredondamento intermediário de cada componente
antes da subtração.)*

### Discretização

A discretização converte um atributo numérico contínuo em um atributo
categórico/nominal (intervalos ou *bins*). Pode ser classificada em dois
eixos independentes:

- **Supervisionada** (usa o rótulo da classe para escolher os cortes) vs.
  **não supervisionada** (usa apenas a distribuição do próprio atributo);
- **Top-down** (parte de um único intervalo e vai subdividindo,
  *particional*) vs. **bottom-up** (parte de cada valor como seu próprio
  intervalo e vai fundindo, *aglomerativo*).

*Figura: hierarquia de agrupamento em "bottom-up" (aglomerativo, seta
subindo, do nível mais fino ao mais grosso) e "top-down" (particional, seta
descendo); cada nível da hierarquia agrupa os elementos-folha do nível
anterior em conjuntos progressivamente maiores.*

Uma técnica não supervisionada muito comum é o **encaixotamento
(binning) via histograma**: os valores contínuos de preço, por exemplo,
são agrupados em faixas nomeadas (`Baixo` (1-10), `Médio` (11-20), `Alto`
(21-30)) e cada objeto recebe apenas o rótulo da faixa em que caiu,
descartando o valor exato.

Três estratégias de *binning* sobre o mesmo conjunto de dados 1D, para
comparação:

- **Equal width (binning)**: os intervalos têm a mesma largura numérica,
  mas podem conter quantidades muito diferentes de pontos;
- **Equal frequency (binning)**: os intervalos são ajustados para conter
  aproximadamente a mesma quantidade de pontos, ainda que com larguras
  diferentes;
- **K-means clustering**: os cortes são definidos pelos centros/fronteiras
  encontrados por um algoritmo de agrupamento, o que tende a produzir
  melhores resultados (bins mais coerentes com a densidade real dos
  dados) do que as duas estratégias puramente geométricas acima.

---

## Resumo

O pré-processamento é um pipeline de decisões encadeadas: primeiro entender
a origem e a natureza dos erros (ausência, ruído, inconsistência), depois
limpar, integrar múltiplas fontes, reduzir volume/dimensionalidade quando
necessário, e por fim transformar a escala e a representação dos atributos
para o algoritmo de mineração escolhido. A ordem importa: como visto na
limpeza de dados, resolver um problema frequentemente revela ou habilita a
solução do próximo.

---

## Exercícios

### Questão 1: normalização Min-Max

Considere a base de exemplo com os atributos `Age` ($X_1$) e `Income`
($X_2$):

| Objeto   | Age ($X_1$) | Income ($X_2$) |
|----------|-------------|----------------|
| $x_1$    | 12          | 300            |
| $x_2$    | 14          | 500            |
| $x_3$    | 18          | 1000           |
| $x_4$    | 23          | 2000           |
| $x_5$    | 27          | 3500           |
| $x_6$    | 28          | 4000           |
| $x_7$    | 34          | 4300           |
| $x_8$    | 37          | 6000           |
| $x_9$    | 39          | 2500           |
| $x_{10}$ | 40          | 2700           |

a) Calcule a distância euclidiana entre $x_1$ e $x_2$ usando os valores
brutos. b) Normalize `Age` e `Income` para o intervalo $[0,1]$ usando
Min-Max. c) Recalcule a distância euclidiana entre $x_1$ e $x_2$ com os
valores normalizados e comente o efeito da normalização.

**Resolução:**

a) Distância nos valores brutos:

$$\|\mathbf{x}_1 - \mathbf{x}_2\| = \|(2, 200)^T\| = \sqrt{2^2+200^2} = \sqrt{40004} \approx 200{,}01$$

b) Com $min_{Age}=12$, $max_{Age}=40$, $min_{Income}=300$,
$max_{Income}=6000$, aplicando $v_i' = \dfrac{v_i - min_A}{max_A - min_A}$:

$$Age' = (0;\ 0{,}071;\ 0{,}214;\ 0{,}393;\ 0{,}536;\ 0{,}571;\ 0{,}786;\ 0{,}893;\ 0{,}964;\ 1)$$

$$Income' = (0;\ 0{,}035;\ 0{,}123;\ 0{,}298;\ 0{,}561;\ 0{,}649;\ 0{,}702;\ 1;\ 0{,}386;\ 0{,}421)$$

c) Distância após a normalização:

$$
\begin{aligned}
\|\mathbf{x}_1' - \mathbf{x}_2'\| &= \|(0,0)^T - (0{,}071,\ 0{,}035)^T\| \\
&= \|(-0{,}071,\ -0{,}035)^T\| = 0{,}079
\end{aligned}
$$

A distância cai de $\approx 200{,}01$ para $\approx 0{,}079$: nos dados
brutos, `Income` (escala de milhares) dominava totalmente o cálculo,
tornando a diferença de $2$ anos em `Age` irrelevante. Após o Min-Max,
ambos os atributos passam a contribuir em proporção comparável para a
distância, o que é essencial para qualquer algoritmo baseado em distância
(k-NN, k-means, etc.).

### Questão 2: normalização Z-score

Usando a mesma base da Questão 1, com $\bar{Age}=27{,}2$,
$\sigma_{Age}=9{,}77$, $\bar{Income}=2680$, $\sigma_{Income}=1726{,}15$:
a) normalize `Age` e `Income` por z-score; b) calcule a distância entre
$x_1$ e $x_2$ com os valores normalizados; c) explique por que o z-score é
preferível ao Min-Max quando a base contém outliers ou quando $min_A$/
$max_A$ não são conhecidos a priori.

**Resolução:**

a) Aplicando $v_i' = \dfrac{v_i - \bar{A}}{\sigma_A}$:

$$Age' = (-1{,}56;\ -1{,}35;\ -0{,}94;\ -0{,}43;\ -0{,}02;\ 0{,}08;\ 0{,}70;\ 1{,}0;\ 1{,}21;\ 1{,}31)$$

$$Income' = (-1{,}38;\ -1{,}26;\ -0{,}97;\ -0{,}39;\ 0{,}48;\ 0{,}77;\ 0{,}94;\ 1{,}92;\ -0{,}10;\ 0{,}01)$$

b) Distância entre $x_1'$ e $x_2'$:

$$
\begin{aligned}
\|\mathbf{x}_1' - \mathbf{x}_2'\| &= \|(-1{,}56,\ -1{,}38)^T - (-1{,}35,\ -1{,}26)^T\| \\
&= \|(-0{,}18,\ -0{,}12)^T\| = 0{,}216
\end{aligned}
$$

c) O z-score não depende dos valores extremos ($min_A$, $max_A$) da base,
apenas da média e do desvio padrão; por isso (i) pode ser calculado mesmo
quando os extremos verdadeiros da distribuição são desconhecidos (ex.:
fluxo contínuo de dados, onde o máximo futuro é incerto), e (ii) um único
outlier extremo desloca pouco a média e o desvio padrão de uma base grande,
enquanto no Min-Max esse mesmo outlier redefiniria sozinho $max_A$ (ou
$min_A$), comprimindo artificialmente todos os demais valores normalizados
para perto de $0$. Uma variante ainda mais robusta substitui $\sigma_A$
pelo desvio médio absoluto $s_A = \frac{1}{n}\sum_i |v_i - \bar{A}|$,
reduzindo ainda mais a influência de outliers (que são penalizados
linearmente, e não quadraticamente).

---

## Bibliografia

- Jiawei Han, Micheline Kamber & Jian Pei. *Data Mining - Concepts and
  Techniques*. Morgan Kaufmann, 2012.
- Mohammed J. Zaki & Wagner Meira Jr. *Data Mining and Analysis - Fundamental
  Concepts and Algorithms*. Cambridge University Press, 2014.
- Leandro de Castro & Daniel Ferrari. *Introdução à Mineração de Dados:
  Conceitos Básicos, Algoritmos e Aplicações*. Saraiva, 2017.
