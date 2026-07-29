# Preparação para perguntas: apresentação do projeto prático

Respostas curtas para a defesa. Os valores citados vêm dos notebooks em
`produto/` e do relatório em `paper/`; a seção de perguntas prováveis é
baseada nos slides da disciplina (anotações em `stdy_content/`).

---

## 0. Dúvidas pessoais já resolvidas aqui (busque pelo texto em negrito)

- **O que é GridSearchCV?** (busca em grade exaustiva + CV, para achar a
  melhor combinação de hiperparâmetros). Seção 1.
- **O que é ensemble learning?** (combinar modelos, homogêneo vs.
  heterogêneo). Seção 1.
- **O que se tira da matriz de correlação?** e o que foi de fato removido
  por vazamento vs. o que só ficou como diagnóstico de redundância.
  Seção 2.
- **Eixos do grid `dist-numericos.png`** (X = valor do atributo, Y =
  densidade normalizada, grid é só paginação). Seção 2.
- **`IsHTTPS`/`HasTitle`/`HasSocialNet` têm mesma "distinção"?** (não; a
  leitura correta é o gap entre barras, não a altura). Seção 2.
- **Por que Pearson e não Spearman/Kendall**. Seção 2.
- **O que fizemos com os outliers detectados (IQR×3)?** (nada, só
  diagnóstico). Seção 2.
- **Seleção final: foi só top-20, ou união de 26?** (união, 26 atributos
  fixos para os 10 modelos). Seção 2.
- **Diferença entre correlação e ganho de informação**, com exemplo real
  (`LineOfCode`). Seção 2.
- **Como funciona o k-fold k=5, passo a passo** + o que é a CV usada na
  busca de hiperparâmetro. Seção 3.
- **k=3 do k-NN e k=5 do k-fold são o mesmo k?** (não, e como se conectam).
  Seção 4.
- **Fluxo completo do k-NN**: busca em subamostra de 30k → k=3 fixo →
  treino completo (holdout 1×, k-fold 5×) → bootstrap volta a amostrar
  (20k, 30×). Seção 4.
- **Quantas vezes cada modelo é retreinado por protocolo?** (mesmo
  mecanismo para os 10 modelos, só o nº de repetições do bootstrap muda).
  Seção 4.

---

## 1. Conceitos rápidos (para não travar)

**O que é TLD?**
*Top-Level Domain*, o domínio de topo: o último rótulo do endereço (`exemplo.com` → TLD = `com`). Exemplos: `com`, `org`, `br`, `io`, `edu`.
Importa porque alguns TLDs concentram phishing (registro barato, pouca verificação; na base, `top` e `dev` são quase só phishing) e outros são quase só legítimos (`edu`, `jp`).

**O que é z-score?**
Normalização $z = \frac{x - \mu}{\sigma}$: de cada valor subtrai-se a média $\mu$ do atributo e divide-se pelo desvio-padrão $\sigma$. Todos os atributos ficam com média 0 e desvio 1, em escala comparável. $\mu$ e $\sigma$ são calculados só no treinamento para não vazar informação do teste.

**O que é GridSearchCV?**
Busca em grade (*grid search*) + validação cruzada, do scikit-learn: você
define candidatos para cada hiperparâmetro (ex.: k-NN: `k ∈ {3,5,11,21}` ×
métrica), ele testa todas as combinações de forma exaustiva, cada uma
avaliada por uma CV completa (5-fold no nosso caso), e escolhe a combinação
com a melhor média da métrica (F1-macro). Usado para Árvore
(`max_depth`/`min_samples_leaf`), k-NN (`k`/métrica) e AdaBoost
(`n_estimators`/`learning_rate`). Roda inteiramente dentro do treino; o
teste nunca participa da escolha.

**O que é ensemble learning?**
Combinar vários modelos em vez de confiar num só, para que a predição
final seja melhor que a de qualquer um isoladamente. Erros de modelos
diferentes tendem a ser parcialmente independentes (onde um erra, outro
pode acertar), então combinar reduz o erro total. Duas famílias usadas no
trabalho: **homogênea** (vários modelos do mesmo tipo: bagging e boosting,
ver abaixo) e **heterogênea** (modelos de tipos diferentes: votação e
stacking, ver abaixo). Evidência de que funcionou no nosso caso: a
sobreposição de erros (46.808/293/2) mostra que os erros dos 10 modelos são
majoritariamente complementares (só 2 amostras erradas por todos), que é a
condição que torna a combinação eficaz.

**Bagging vs. boosting?**
- *Bagging* (Random Forest): várias árvores treinadas em paralelo sobre reamostragens dos dados; a classe sai por votação. Reduz variância.
- *Boosting* (AdaBoost, XGBoost): modelos treinados em sequência; cada um foca nos erros dos anteriores. Reduz viés.

**Votação vs. stacking?**
- *Votação suave*: média das probabilidades previstas pelos modelos-base (pesos iguais, nada é aprendido na combinação).
- *Stacking*: um **meta-modelo** (Regressão Logística) é treinado sobre as saídas dos modelos-base; ele *aprende* como combiná-los.

**O que é o índice Kappa?**
Taxa de acerto descontando o acerto esperado pelo acaso:
$\kappa = \frac{p_o - p_e}{1 - p_e}$, onde $p_o$ é a concordância observada (acurácia) e $p_e$ a concordância esperada por sorte dadas as proporções marginais. Útil quando as classes são desbalanceadas, pois a acurácia bruta pode enganar; $\kappa = 1$ é acerto perfeito, $\kappa = 0$ é nível de acaso.

**Média macro vs. micro?**
- *Macro*: média simples das métricas por classe (cada classe pesa igual).
- *Micro*: agregação global (cada amostra pesa igual). No caso binário, a micro coincide com a acurácia. Usamos F1-macro para dar peso igual a phishing e legítima.

**Por que o bootstrap se chama 0,632?**
Sorteando $N$ amostras com reposição, a probabilidade de uma amostra nunca
ser sorteada é $(1 - 1/N)^N \approx e^{-1} \approx 0{,}368$; logo, em média,
$63{,}2\%$ das amostras distintas entram no treino e as $36{,}8\%$ restantes
(*out-of-bag*) formam o teste. A estimativa final pondera
$0{,}632 \cdot Acc_{oob} + 0{,}368 \cdot Acc_{treino}$, compensando o
pessimismo do OOB (treinou com menos dados) com o otimismo da avaliação no
próprio conjunto.

**ROC vs. Precision-Recall?**
Ambas avaliam o modelo em todos os limiares de confiança. A ROC cruza a
taxa de verdadeiros positivos ($TPR = TP/P$, o recall) com a taxa de falsos
positivos ($FPR = FP/N$); a PR cruza precisão com recall e é mais sensível
quando a classe de interesse é minoritária.

---

## 2. Dados e preparação

**Por que remover `URLSimilarityIndex` se ele acerta 99,67% sozinho?**
Porque é vazamento da resposta: ele (como `TLDLegitimateProb` e
`URLCharProb`) é calculado a partir dos rótulos da própria base. Numa URL
nova, de rótulo desconhecido, esse valor não existiria. Mantê-lo mediria a
capacidade de reler a resposta, não de aprender padrões.

**Por que não usar os atributos de texto bruto (`URL`, `Domain`, `Title`)?**
Seus conteúdos já estão representados por contrapartes quantitativas
(`URLLength`, `HasTitle`, medidas de similaridade etc.). Usá-los diretamente
exigiria NLP/heurísticas fora do escopo e induziria memorização de domínios
específicos: o modelo decoraria "paypal.com é legítimo" em vez de aprender
estrutura.

**O slide diz que `IsHTTPS`, `HasTitle`, `HasSocialNet` têm prevalência muito
distinta entre classes, mas `HasTitle` não parece o mais discriminativo?**
Correto, o reparo é válido. "Distinta" se refere ao gap entre a barra
laranja (phishing) e azul (legítima) do mesmo atributo, não ao quão alta é a
barra. Lendo os valores reais de `prevalencia-binarios.png`: `IsHTTPS`
(~49% vs. ~100%, gap ~51 pontos), `HasTitle` (~68% vs. ~100%, gap ~32
pontos, o menor dos três) e `HasSocialNet` (~1% vs. ~80%, gap ~79
pontos, o maior do gráfico inteiro; quase um indicador binário de
legitimidade). `HasTitle` inclusive tem gap menor que outros atributos nem
citados no slide, como `HasCopyrightInfo` (~75) e `HasDescription` (~70).
A pegadinha é visual: `IsHTTPS`/`HasTitle` têm as duas barras grandes
(ambas perto de 100%), o que parece "robusto", enquanto `HasSocialNet` tem a
barra de phishing quase invisível (~1%). Visualmente é discreta, mas é aí
que mora o maior gap. Os três do slide são exemplos didáticos
de atributos que discriminam bem, não uma alegação de que são os 3 com maior
diferença.

**Por que top-30 TLDs + "outros" (31 categorias)?**
O TLD tem centenas de valores distintos; one-hot geraria centenas de
colunas, a maioria com pouquíssimas amostras (nada para aprender, risco de
sobreajuste). Os 30 mais frequentes cobrem a grande maioria das ocorrências;
o resto vira a categoria residual "outros". A contagem de frequência usa
só o treinamento.

**Por que z-score e não min-max?**
Ambos serviriam; o z-score ($z = (x-\mu)/\sigma$) é menos sensível a valores
extremos que o min-max ($x' = \frac{x - x_{min}}{x_{max} - x_{min}}$, que
espreme todos os demais valores se houver um outlier no denominador), e a
base tem muitos extremos, ex.: `URLLength` e `LineOfCode` com caudas longas.
O essencial é colocar atributos de magnitudes muito diferentes em escala
comparável para os modelos sensíveis a distância (k-NN, MLP, Regressão
Logística).

**Por que não normalizar os 17 binários?**
Valores 0/1 já estão em escala naturalmente comparável. Normalizar
destruiria a interpretação de presença/ausência sem ganho.

**Por que não usar SMOTE/rebalanceamento?**
O desbalanceamento é leve (57,2% vs. 42,8%), longe do regime em que
rebalancear ajuda. A estratificação nas divisões já preserva as proporções.
Rebalancear introduziria amostras sintéticas sem necessidade.

**Calculamos outliers (IQR×3): o que fizemos com eles?**
Só diagnóstico; não removemos nada. O código conta e reporta
quantidade/percentual de outliers por coluna (limites $Q1 - 3\cdot IQR$ e
$Q3 + 3\cdot IQR$), mas nenhuma linha é descartada. Dois pontos: (1) usamos
fator 3, não o 1,5 padrão; é mais permissivo, sinaliza só extremos
reais, evitando marcar como "erro" uma variação legítima (atributos de
conteúdo como `LineOfCode`/`NoOfJS` são naturalmente de cauda longa); (2) a
justificativa é que árvores (Árvore, RF, XGBoost) são robustas a outliers
por construção (particionam por limiar, não por distância/média).
Ressalva, se questionarem: a normalização z-score não torna k-NN,
MLP ou Regressão Logística imunes a outliers, só coloca os atributos em
escala comparável; um valor extremo ainda desloca $\mu$/$\sigma$ do
z-score e ainda pesa na distância (k-NN) ou no gradiente (MLP). É uma
limitação reconhecida, não tratada explicitamente para esses três modelos.

**Por que cortar os rankings no top-20 (26 atributos finais)?**
Equilíbrio entre dois riscos: corte menor descartaria atributos
complementares; usar os 48 manteria redundantes e pouco informativos. A união
dos dois top-20 (correlação ∪ ganho de informação) deu 26 (atributos bem
colocados nos dois rankings entram uma vez só).

**Por que dois critérios de seleção?**
São complementares: correlação de Pearson captura relação linear; ganho
de informação (informação mútua) captura dependências não lineares que a
correlação não vê.

**Prova concreta da diferença: quais atributos aparecem só num ranking?**
Comparando as duas top-20 reais (`correlacao-alvo.png` ×
`ganho-informacao.png`): 14 atributos aparecem nos dois
(`HasSocialNet`, `HasCopyrightInfo`, `HasDescription`, `IsHTTPS`,
`DomainTitleMatchScore`, `HasSubmitButton`, `IsResponsive`,
`URLTitleMatchScore`, `SpacialCharRatioInURL`, `DegitRatioInURL`,
`LetterRatioInURL`, `NoOfOtherSpecialCharsInURL`, `NoOfSelfRef`, `NoOfJS`).
Só na correlação (6): `HasHiddenFields`, `HasFavicon`,
`CharContinuationRate`, `HasTitle`, `Robots`, `Pay`, atributos binários
diretos, cuja relação linear já captura quase toda a informação. Só no
ganho de informação (6): `LineOfCode`, `NoOfExternalRef`, `NoOfImage`,
`LargestLineLength`, `NoOfCSS`, `NoOfDegitsInURL`, todos de conteúdo da
página. O caso mais forte: `LineOfCode` é o #1 do ganho de informação
(0,60) mas nem entra no top-20 de correlação. A relação dele com a classe
provavelmente não é monotônica (ex.: phishing tende a páginas muito curtas
OU muito infladas de código), o que cancela o $r$ de Pearson mas não afeta
a informação mútua, que não assume nenhuma forma de relação. 14+6+6 = 26,
batendo com o total de atributos selecionados.

**Por que Pearson especificamente, e não Spearman/Kendall?**
Pearson mede força e direção de uma relação linear
($r = \frac{\sum(x-\bar x)(y-\bar y)}{\sqrt{\sum(x-\bar x)^2}\sqrt{\sum(y-\bar
y)^2}} \in [-1,1]$). É o critério canônico ensinado na disciplina, rápido de
calcular para todos os pares (`df.corr()`) e diretamente interpretável
(sinal = direção, magnitude = força). Limitação conhecida: só enxerga
relação linear, pode esconder dependências fortes mas não lineares (ex.: em
U); por isso ela não é usada sozinha, e sim complementada pelo ganho de
informação (§4.2), que captura qualquer dependência estatística, linear ou
não. Spearman/Kendall (baseados em rank, capturam relação monotônica) ficam
no meio do caminho entre os dois e não foram usados por não trazerem ganho
claro: a informação mútua já é mais geral que eles (não se limita a
relações monotônicas).

**O que se tira da matriz de correlação (`correlacao.png`)?**
Duas leituras diferentes na mesma figura:
- Redundância entre atributos (o objetivo principal): pares com
  $|r| > 0{,}9$ medem quase a mesma coisa e são candidatos a descartar um dos
  dois. Exemplos reais na nossa matriz: `URLTitleMatchScore` vs.
  `DomainTitleMatchScore` ($r=0{,}96$) e `NoOfLettersInURL` vs. `URLLength`
  ($r=0{,}96$). Isso importa principalmente para modelos sensíveis a
  colinearidade (Regressão Logística, k-NN).
- Correlação com o alvo (linha/coluna `label`, incluída no mesmo cálculo):
  aqui é onde aparece o vazamento; `URLSimilarityIndex` tem $r=0{,}86$ com
  o rótulo, muito acima do resto, reforçando por que ele foi excluído. Essa
  leitura é a mesma ideia do gráfico `correlacao-alvo.png` da seção de
  seleção de atributos, só que calculada sobre os candidatos numéricos e sem
  o corte do top-20.
- A máscara triangular só evita repetir cada par duas vezes (a matriz é
  simétrica); não muda a interpretação.

**Só o `URLSimilarityIndex` é removido, ou os outros pares com `|r|>0,9` também?**
Só os 3 de vazamento (`URLSimilarityIndex`, `TLDLegitimateProb`,
`URLCharProb`) são removidos, e por regra explícita no código
(`CORPUS_DERIVED_COLS`), não por correlação alta. Prova disso é que
`TLDLegitimateProb` tem só $r=0{,}10$ com o alvo e ainda assim é excluído,
porque é derivado dos próprios rótulos, não porque "prevê demais". Os
outros pares redundantes entre si ($|r|>0{,}9$, ex.: `URLTitleMatchScore` ×
`DomainTitleMatchScore` = 0,96; `NoOfLettersInURL` × `URLLength` = 0,96)
não passam por uma etapa explícita de remoção; a matriz de correlação
os aponta só como diagnóstico. Na prática a redundância às vezes se resolve
sozinha (checando as 26 features finais: `URLTitleMatchScore` entrou,
`DomainTitleMatchScore` não; já `NoOfLettersInURL` e `URLLength` ficaram
os dois de fora), como efeito colateral do corte top-20, não como
critério ativo. Se perguntarem: é uma limitação a admitir,
não um passo que fizemos e esquecemos de citar.

**O que são os eixos do grid `dist-numericos.png` (distribuição por classe)?**
Não é uma matriz, é um grid de 16 histogramas (4×4), um por atributo; a
posição na grade não tem significado, é só paginação (preenche esquerda→
direita, cima→baixo). Dentro de cada painel:
- Eixo X: o valor do próprio atributo, em escala própria dele (cada
  painel tem sua faixa, ex.: `LetterRatioInURL` vai de 0 a ~0,8,
  `DomainLength` vai de 0 a ~100).
- Eixo Y: densidade normalizada (`density=True`), não contagem bruta;
  a área sob a curva de cada classe soma 1. Por isso a altura pode passar de
  1 ou até 30 quando a distribuição é bem concentrada (ex.:
  `CharContinuationRate` quase toda em 1,0 para legítimas), e não dá para
  comparar alturas entre painéis diferentes, só a forma dentro do mesmo
  painel.
- Cor: laranja = Phishing, azul = Legítima. O que importa é o quanto as
  duas curvas se separam (mais separação = atributo mais discriminativo).

---

## 3. Protocolos e validação

**Por que 5 folds e não 10?**
- Com 188 mil amostras de treino, cada fold de validação tem ~37,7 mil
  amostras, o que já dá estimativas muito estáveis (maior desvio observado:
  0,0008).
- 10 folds dobraria o custo (10 retreinos × 10 modelos) com ganho marginal.
- 5 é o padrão usual na literatura quando a base é grande.
- Ponto fraco: com só 5 folds, testes pareados como Wilcoxon perdem
  sensibilidade (p mínimo 0,0625), o que está declarado como limitação.

**Por que holdout 80/20?**
Proporção usual que deixa o teste com 47.159 amostras, mais que suficiente
para estimar taxas de erro da ordem de 0,01%. A partição é estratificada e
com semente fixa (RANDOM_STATE = 42), então é reprodutível e igual para os
10 modelos. O holdout é o protocolo indicado para grandes
bases, como a nossa.

**Por que o Bootstrap usou só 20.000 amostras?**
É o protocolo mais caro: o modelo é retreinado a cada repetição. A
subamostra estratificada de 20 mil mantém as proporções de classe e torna o
custo viável. Também é coerente com a literatura: o bootstrap é recomendado
para datasets pequenos, e usamos a subamostra para simular esse regime e
medir a sensibilidade à composição do treinamento; a estimativa final é a do
holdout.

**Por que leave-one-out foi descartado?**
Exigiria um treinamento por amostra: 235 mil retreinos × 10 modelos.
Inviável, e desnecessário com essa quantidade de dados. Além do custo, o
LOO tem teste unitário, que não reflete a distribuição de classes em cada
iteração.

**Por que a mesma seed/partição para todos os modelos?**
Para que as diferenças observadas reflitam os classificadores, não o
sorteio dos dados. Usar os mesmos folds viabiliza os testes estatísticos
pareados (Friedman compara os modelos fold a fold).

**O teste nunca vazou para o ajuste?**
Não: normalização (média/desvio), codificação do TLD (contagem de
frequência), seleção de atributos e busca de hiperparâmetros usaram somente
o conjunto de treinamento. A busca em grade usou validação cruzada dentro
do treino; o papel de "conjunto de validação" foi cumprido pelos folds
internos do GridSearchCV, e o teste ficou intocado até a avaliação final.

---

## 4. Modelos e hiperparâmetros

**Por que profundidade máxima 20 na Árvore/Random Forest?**
Não foi escolha manual: a busca em grade testou `max_depth ∈ {5, 10, 20,
None}` × `min_samples_leaf ∈ {1, 5, 20}` com validação cruzada de 5 folds, e
20 (com folha mínima 1) maximizou o F1-macro. Profundidade 20 já captura as
interações relevantes; `None` (sem limite) não melhorou e aumenta o risco de
sobreajuste; o gap treino-teste da árvore ficou em 0,0012. Limitar
profundidade é uma forma de pré-poda, o mecanismo anti-overfitting visto em
aula.

**Por que k=3 no k-NN? E a métrica?**
Grade: `k ∈ {3, 5, 11, 21}` × métrica `{euclidiana, manhattan}`. Venceu k=3
com Manhattan ($d(x,y) = \sum_i |x_i - y_i|$). Como a predição do k-NN
custa $O(n \times d)$, a busca foi feita numa subamostra
estratificada de 30 mil amostras, mas a avaliação final usou o treino
completo com os melhores hiperparâmetros.

**Resumo do fluxo completo do k-NN, do início ao fim:**
(1) Busca (30k): subamostra estratificada de 30 mil do treino, testa 8
combinações (`k ∈ {3,5,11,21}` × métrica) via `GridSearchCV` com CV de 5
folds nessa subamostra; vence k=3 + Manhattan. Motivo da subamostra:
k-NN não treina de fato, mas cada predição custa $O(n \times d)$; testar 8
combinações × 5 folds nas 188 mil linhas inteiras só pra achar o
hiperparâmetro seria caro demais. (2) Com k=3 fixo, o modelo é ajustado e
avaliado sobre o treino completo (188.636 amostras) em 3 momentos: 1×
no Holdout, 5× no K-Fold (um por fold, protocolo 2), e volta a usar uma
subamostra (20k, não as 188k) 30× no Bootstrap .632, único protocolo em
que o custo de recomeçar do zero a cada repetição justifica reduzir os
dados de novo. "Treino completo" vale, portanto, para holdout e k-fold; só o
bootstrap usa amostra reduzida, e por um motivo diferente do da busca de
hiperparâmetro (lá é custo de predição/tuning, aqui é custo de re-treinar
$n$ vezes).

**k=3 do k-NN e k=5 do k-fold são o mesmo k? Por que a confusão?**
Não têm relação; é só coincidência de letra. `k` do k-NN é hiperparâmetro do
modelo: quantos vizinhos ele consulta para votar a classe (candidatos
testados: `{3, 5, 11, 21}`, venceu 3). `k` do k-fold é o protocolo de
validação usado para avaliar os 10 modelos (5 partições dos dados). A
ligação entre os dois: a busca em grade do k-NN usou CV de 5 folds
internamente para pontuar cada candidato de vizinhos; foi dentro desse
esquema de 5 partes que "3 vizinhos" venceu por ter a melhor média de
F1-macro. Depois do ajuste, k=3 fica fixo no modelo final, que por sua vez é
avaliado nos protocolos (holdout, k-fold k=5, bootstrap) como qualquer outro.

**Por que 200 estimadores e learning rate 1,0 no AdaBoost?**
Grade: `n_estimators ∈ {50, 100, 200}` × `learning_rate ∈ {0,5; 1,0}`;
venceu 200 com 1,0 na CV.

**E o XGBoost, não teve busca?**
Usou configuração fixa usual (300 estimadores, profundidade 6,
learning rate 0,1, log-loss), que já entregou o melhor resultado geral sem
ajuste. Se perguntarem "podia melhorar?": sim, uma busca poderia refinar,
mas com 5 FN em 47 mil amostras a margem é mínima.

**Por que a MLP tem 128/64 neurônios, 20 épocas, Adam?**
Configuração padrão razoável para dados tabulares desta escala: duas camadas
ocultas em funil (128→64), otimizador Adam (lr 0,001), batch 512, 20 épocas
(a loss estabiliza antes disso). Sem busca exaustiva: o objetivo era ter um
representante não linear, e ela já empatou com os ensembles (7 FN).

**Por que esses 10 modelos?**
Um representante por família: linear (LogReg), probabilístico (NB), simbólico
(Árvore), baseado em instâncias (k-NN), redes neurais (MLP), bagging (RF),
boosting (AdaBoost, XGBoost) e combinação heterogênea (Votação, Stacking).
Cobre paradigmas distintos de aprendizado, inclusive os dois lados do
espectro *eager* (árvores, redes) vs. *lazy* (k-NN) visto em aula.

**Quais modelos entram na Votação e no Stacking?**
- Votação suave: LogReg + Árvore + RF + AdaBoost (média das probabilidades).
- Stacking: Árvore + RF + AdaBoost como base; LogReg como meta-modelo.

---

## 5. Resultados e estatística

**Acurácia de 0,9999 não é suspeita demais?**
A base é muito separável; o artigo original reporta ~99,7%. Nós inclusive
removemos os atributos que embutiam a resposta e a acurácia continuou
alta, porque os atributos de conteúdo são muito discriminativos. Por isso a
comparação usa critérios mais finos (FN, estabilidade, testes estatísticos),
e as limitações reconhecem que a base comprime as diferenças.

**Por que Friedman e não ANOVA/t-test?**
Friedman é não paramétrico (usa ranks): não assume normalidade nem
homogeneidade de variâncias das métricas por fold, suposições difíceis de
sustentar com 5 observações. É a recomendação clássica de Demšar (2006) para
comparar múltiplos classificadores sobre os mesmos folds.

**Por que o Wilcoxon "não funcionou"?**
Com apenas 5 folds, o menor p-valor possível do Wilcoxon pareado é 0,0625;
após a correção de Holm para 45 comparações, tudo satura em 1,0. Não é um
defeito do trabalho, é matemática do teste. A leitura pareada é feita pelos
ranks médios, cuja direção é uniforme em todos os folds.

**Por que o Naïve Bayes foi tão pior (212 FN)?**
Sua hipótese de independência entre atributos dada a classe é claramente
violada: os atributos de conteúdo (`NoOfJS`, `NoOfCSS`, `NoOfImage`,
`LineOfCode`...) são fortemente correlacionados entre si. Os FN dele se
concentram em phishing "bem construído" (HTTPS, título, favicon, layout
adaptável). Em termos de viés-variância, é um modelo de alto viés,
rígido demais até para o próprio treino (gap negativo de −0,0001).

**Por que o custo do FN é 5?**
Escolha ilustrativa para representar a assimetria: deixar passar phishing
expõe o usuário ao ataque; um alarme falso só bloqueia uma página legítima. O
valor exato não muda a conclusão (o ranking dos modelos se mantém), e isso
está dito explicitamente no relatório.

**O que significa a sobreposição de erros (46.808 / 293 / 2)?**
Das 47.159 amostras de teste: 99,3% nenhum modelo erra; 293 são erradas por
exatamente 1 modelo; só 2 são erradas por todos. Quase não há
"casos impossíveis" e os erros são complementares; é por isso que Votação e
Stacking funcionam.

**A importância por permutação não contradiz o ganho de informação?**
Não, mede outra coisa. Ganho de informação é univariado (o atributo
sozinho); permutação mede a dependência do modelo treinado. `NoOfJS` e
`NoOfCSS` são informativos sozinhos mas redundantes entre si (embaralhou um,
o modelo compensa com o outro); `IsHTTPS` tem ganho moderado (0,25) mas
nenhum substituto, por isso lidera a permutação (0,077).

**E se usarem só a URL (sem baixar a página)?**
Testamos: com os 6 atributos de URL a acurácia cai de 0,9990→0,9893 (LogReg),
0,9983→0,9944 (Árvore), 0,9997→0,9963 (RF). Continua bem separável, mas o
conteúdo responde pela última ordem de grandeza do erro.

**Houve sobreajuste?**
Desprezível: maior gap treino-teste = 0,0012 (Árvore); ensembles ~0,0003. O
NB tem gap negativo (−0,0001), típico de modelo rígido demais.

---

## 6. Perguntas prováveis a partir dos slides da disciplina

### Avaliação quantitativa

**Monte a matriz de confusão e explique cada célula.**
Linhas = classe real, colunas = classe predita. No binário: TP (positivo
acertado), FN (positivo perdido), FP (negativo apontado como positivo), TN
(negativo acertado). No nosso caso, positivo = phishing: FN é phishing que
passou (custo alto) e FP é página legítima bloqueada. A matriz ideal é
diagonal, e as nossas ficaram quase diagonais (XGBoost: 5 FN e 1 FP em
47.159 amostras).

**Defina acurácia, precisão, recall e especificidade.**
$accuracy = \frac{TP+TN}{P+N}$; $precision = \frac{TP}{TP+FP}$ ("do que
apontei como phishing, quanto era mesmo?"); $recall = \frac{TP}{P}$ ("do
phishing real, quanto encontrei?"); $specificity = \frac{TN}{N}$ (o recall
da classe negativa). Taxa de erro é o complemento: $1 - accuracy$.

**O que o F1 equilibra? E o F-beta?**
$F_1 = \frac{2 \cdot precision \cdot recall}{precision + recall}$ é a média
harmônica, que só é alta se precisão e recall forem ambos altos.
$F_\beta = \frac{(1+\beta^2)\,precision \cdot recall}{\beta^2 \cdot precision + recall}$:
$\beta > 1$ pesa mais o recall, $\beta < 1$ mais a precisão. No nosso
problema, $\beta > 1$ seria coerente com priorizar FN; a acurácia sensível
ao custo cumpre esse papel.

**Como se calculam as médias macro e micro para uma medida binária qualquer?**
Generalizando $B(tp,tn,fp,fn)$ (acurácia, precisão, recall, F1...) para $q$
classes no esquema um-contra-todos: macro é a média simples por classe,
$B_{macro} = \frac{1}{q}\sum_{\lambda=1}^{q} B(tp_\lambda, tn_\lambda,
fp_\lambda, fn_\lambda)$ (peso igual por classe); micro soma os
contadores de todas as classes antes de aplicar a fórmula uma única vez,
$B_{micro} = B\!\left(\sum_\lambda tp_\lambda, \sum_\lambda tn_\lambda,
\sum_\lambda fp_\lambda, \sum_\lambda fn_\lambda\right)$ (peso igual por
amostra). No nosso binário a micro-F1 coincide com a acurácia; por isso
reportamos F1-macro, que penaliza um modelo que só acerta a classe
majoritária.

**O que são os eixos da curva ROC? O que significa a AUC?**
Eixo $x$ = $FPR = FP/N$; eixo $y$ = $TPR = recall = TP/P$; cada ponto da
curva corresponde a um limiar de confiança diferente, e a diagonal é o
classificador aleatório. AUC (*area under the curve*) resume o desempenho em
todos os limiares num único número: 0,5 é aleatório, 1 é perfeito. No
nosso trabalho as AUC-ROC vão de 0,9981 (Naïve Bayes) a 1,0000; a ampliação
do gráfico mostra que o grupo dos *ensembles* domina em toda a faixa de
limiares, então a vantagem deles não depende de onde se corta a confiança.

**Como o limiar de confiança afeta FP e FN? Que limiar vocês usaram?**
Limiar alto → mais rigoroso → mais $FN$ (rejeita positivos de confiança
moderada); limiar baixo → mais permissivo → mais $FP$. Usamos o limiar
padrão de 0,5 (a classe de maior escore vence). Como o custo do FN
(phishing) é maior no nosso critério, uma extensão natural seria baixar o
limiar da classe phishing para trocar FP por FN. Não fizemos isso
explicitamente, mas é o gancho da "avaliação sensível a custo"
vista em aula.

**Existe uma forma de acurácia que já embuta o custo do erro?**
Sim: $A = \dfrac{\sum_i c_i\, n_i\, a_i}{\sum_i c_i\, n_i}$, ponderando a
acurácia de cada classe ($a_i$) pelo custo do erro ($c_i$) e pelo tamanho da
classe ($n_i$): uma classe cara e com acurácia ruim puxa o total para
baixo mais do que a média simples indicaria. Não usamos essa fórmula
específica, mas o princípio é o mesmo do nosso "custo do FN = 5": o erro
mais caro deve pesar mais na comparação final entre modelos.

**Por que acurácia global engana com classes desbalanceadas?**
Exemplo dos slides (`buys_computer`): acurácia global 95,42%, mas a classe
minoritária acerta só 86,27%. A média global esconde o desempenho por classe;
por isso reportamos F1-macro, Kappa e a matriz de confusão completa. Nosso
desbalanceamento é leve, mas a lição vale: olhamos FN separadamente.

**O que é o baseline ZeroR? Qual seria na sua base?**
O preditor trivial: sempre a classe majoritária (ou a média, em regressão).
Na nossa base: chutar "legítima" sempre dá 57,2% de acurácia. Todo modelo
precisa superar com folga esse piso; os nossos ficam acima de 99,4%.

**MSE vs. MAE: qual a diferença?**
$MSE = \frac{1}{n}\sum_i (p_i - a_i)^2$ amplifica erros grandes (enfatiza
outliers); $MAE = \frac{1}{n}\sum_i |p_i - a_i|$ mantém a magnitude e a
unidade do erro individual. O erro relativo ($|p-a|/a$) compara erros em
escalas diferentes. Nosso problema é de classificação, então usamos métricas
de matriz de confusão, mas a lógica de custo assimétrico é análoga.

### Protocolos experimentais

**Qual o dilema fundamental do holdout?**
Mais dados no treino dão um classificador melhor; mais dados no teste dão
uma estimativa mais precisa. Com base finita, um rouba do outro. Mitigamos
com uma base grande (o teste de 20% ainda tem 47 mil amostras) e
complementamos com k-fold e bootstrap.

**Estimativa pessimista, otimista e ponderada: o que é cada uma?**
Pessimista: subestima a eficácia (ex.: o termo OOB do bootstrap, que treina
com ~63,2% das amostras distintas). Otimista: superestima (ex.: avaliar no
próprio treino, ou deixar o teste guiar o ajuste). Ponderada: combina as
duas; o bootstrap 0,632 pondera
$0{,}632 \cdot Acc_{oob} + 0{,}368 \cdot Acc_{treino}$ para
compensar um viés com o outro.

**Como funciona o k-fold com k=5, passo a passo?**
Parte-se só do treino (188.636 amostras, o teste de 47.159 fica
intocado). (1) Embaralha e divide o treino em 5 partes estratificadas
(~37.727 amostras cada, mesma proporção de classes). (2) Roda 5 rodadas:
na rodada $i$, o fold $i$ vira validação e os outros 4 juntos (~150.909
amostras) viram treino daquela rodada; treina e mede a métrica (F1-macro) no
fold de validação. (3) A estimativa final é a média dos 5 scores. Cada
amostra do treino passa por validação exatamente uma vez ao longo das 5
rodadas.

**O que é a CV usada na busca de hiperparâmetros (ex.: do k-NN)?**
É o mesmo procedimento de k-fold acima, usado dentro do
`GridSearchCV` para comparar candidatos de hiperparâmetro; não é uma coisa
separada. Ex. do k-NN: para cada uma das 8 combinações (`k ∈ {3,5,11,21}` ×
métrica `{Euclidiana, Manhattan}`), roda-se o k-fold inteiro (5 rodadas) e
tira-se a média dos 5 scores; a combinação com a melhor média vence
(`k=3` + Manhattan). Só depois desse ajuste o modelo final (fixado nesse
hiperparâmetro) é avaliado no teste, que nunca participa da busca. Ver
também, na seção 4, "k=3 do k-NN e k=5 do k-fold são o mesmo k?".

**O k-NN com k=3 é treinado 5 vezes? E os outros modelos?**
Sim, mas em dois momentos diferentes, e só um conta pro resultado final.
(1) Na busca de hiperparâmetro: 8 combinações × 5 folds = 40 treinos numa
subamostra de 30k, descartados depois de escolher o vencedor (k=3 +
Manhattan). (2) No Protocolo 2 (K-Fold, o que aparece na tabela final): com
k=3 já fixo, um k-NN novo é treinado 5 vezes (uma por fold) sobre o treino
completo (188.636 amostras); é daqui que vem o F1-macro médio reportado.
Além disso, o mesmo k=3 ainda treina mais 1 vez no Protocolo 1 (Holdout)
e mais 30 vezes no Protocolo 3 (Bootstrap .632, grupo "barato"). O mesmo
mecanismo vale para todos os outros 9 modelos: `make_cv(RANDOM_STATE,
n_splits=5)` cria um único `StratifiedKFold` reusado em todos os
notebooks, então os mesmos 5 folds avaliam todo mundo (o que garante a
comparação pareada do teste de Friedman). Só o número de repetições do
Bootstrap muda por modelo: 30× para os "baratos" (LogReg, NB, Árvore,
k-NN), 10× para os "pesados" (RF, AdaBoost, XGBoost, Votação, Stacking) e a
MLP.

**Quais as vantagens do k-fold sobre o holdout simples?**
(1) o treino usa fração $(k-1)/k$ dos dados; (2) todas as amostras
aparecem no teste exatamente uma vez; (3) a variância entre folds estima a
estabilidade do classificador. Usamos os mesmos 5 folds para os 10 modelos,
o que ainda habilita os testes pareados.

**Por que estratificar os folds?**
Para que cada fold preserve a distribuição de classes do conjunto completo;
sem isso, classes raras podem sumir (ou inflar) em algum fold, enviesando a
estimativa. Estratificamos tudo: holdout, k-fold e a subamostra do bootstrap.

**Para que servem treino, validação e teste? Vocês tinham validação?**
Treino constrói o modelo; validação ajusta hiperparâmetros e seleciona
modelo; teste avalia uma única vez ao final. Se o teste orienta o ajuste, a
estimativa fica otimista (enviesamento). Nossa "validação" foram os folds
internos do GridSearchCV dentro do treino; o teste nunca participou de
nenhuma decisão.

**Depois de avaliar, pode juntar tudo para treinar o modelo final?**
Sim, é a "maximização dos conjuntos" dos slides: fixados os
hiperparâmetros, funde-se treino+validação para re-treinar; e o modelo de
produção pode usar todos os dados, pois a estimativa de eficácia já foi
obtida sobre o teste intocado.

**Holdout, k-fold, bootstrap, leave-one-out: quando usar cada um?**
- *Holdout*: bases grandes, quando até a fração de teste continua
  numerosa (nosso caso, com 47.159 amostras de teste).
- *K-fold* (estratificado): tamanho médio/grande, quando se quer estimar
  variância/estabilidade sem o custo do LOO (nosso uso, com 5 folds).
- *Bootstrap 0,632*: bases pequenas, quando não se pode "desperdiçar"
  amostras num teste fixo; usamos numa subamostra de 20 mil para
  simular esse regime, já que a base inteira é grande.
- *Leave-one-out*: bases muito pequenas, quando cada amostra importa e o
  custo de $N$ retreinos é viável; inviável na nossa escala (235 mil
  amostras × 10 modelos).

### Árvores de decisão

**Como uma árvore de decisão é construída?**
Dividir e conquistar: escolhe-se o atributo que melhor separa as classes,
particiona-se a base pelos valores dele e repete-se recursivamente em cada
ramo, até um critério de parada (nó puro, sem atributos restantes, ou
limites como profundidade máxima).

**O que é entropia e ganho de informação?**
Entropia mede impureza: $H(S) = -\sum_c p_c \log_2 p_c$ (0 = nó puro; 1 =
50/50 no binário). Ganho de informação do atributo $A$:
$Gain(A) = H(S) - \sum_v \frac{|S_v|}{|S|} H(S_v)$ mede quanto
particionar por $A$ reduz a impureza; o ID3 escolhe o maior ganho. É o mesmo
conceito que usamos na seleção de atributos (informação mútua com a classe).

**Ganho de informação favorece atributos com muitos valores. Como corrigir?**
Com a taxa de ganho (C4.5): divide-se o ganho pelo *split info*
$-\sum_v \frac{|S_v|}{|S|}\log_2\frac{|S_v|}{|S|}$, penalizando partições
muito fragmentadas. Nosso TLD com centenas de valores é esse caso, mais uma
razão para o agrupamento em 31 categorias.

**E o índice de Gini?**
$Gini(S) = 1 - \sum_c p_c^2$, usado pelo CART; é o critério padrão do
scikit-learn e, portanto, o que nossas árvores e florestas efetivamente usam.
Mede a probabilidade de errar a classe sorteando um rótulo pela distribuição
do nó.

**Para que serve a poda?**
Combater overfitting. Pré-poda interrompe o crescimento (profundidade
máxima, mínimo de amostras por folha; nossos `max_depth=20` e
`min_samples_leaf=1` vêm daí, escolhidos por busca em grade); pós-poda deixa
a árvore crescer e depois corta ramos que não melhoram a generalização.

### k-NN e lazy classifiers

**Por que o k-NN é chamado de lazy?**
Não constrói modelo na fase de treino, apenas armazena as instâncias; todo
o trabalho acontece na predição (busca dos vizinhos). O oposto (*eager*,
como árvores e redes) investe no treino e prediz rápido. Por isso a busca de
hiperparâmetros do k-NN foi o gargalo ($O(n \times d)$ por predição) e usou
subamostra de 30 mil.

**O que acontece com k muito pequeno ou muito grande?**
$k$ pequeno deixa o modelo sensível a ruído (fronteira irregular, risco de
overfitting); $k$ grande suaviza demais e mistura classes (underfitting), e
no limite $k = n$ vira o ZeroR. Ímpar evita empate no binário. Nossa grade
testou $k \in \{3, 5, 11, 21\}$ e $k=3$ venceu, coerente com uma base grande
e bem separável, em que os vizinhos imediatos são confiáveis.

**Por que o k-NN exige normalização?**
Porque a distância soma contribuições de todos os atributos: um atributo de
magnitude grande (`LineOfCode`, milhares) dominaria um de magnitude pequena
(razões em $[0,1]$) sem normalização. Daí o z-score antes do k-NN, da MLP e
da LogReg.

**Como acelerar o k-NN?**
Estruturas de indexação: kD-tree (particiona o espaço por hiperplanos;
eficiente em baixa dimensão) e LSH (*Locality-Sensitive Hashing*, hash que
aproxima vizinhança em alta dimensão). No nosso caso não foi necessário: a
avaliação em lote com o scikit-learn foi suficiente.

**Que métricas de distância existem além de Euclidiana e Manhattan?**
Minkowski generaliza as duas: $d(x,y) = \left(\sum_i |x_i-y_i|^p\right)^{1/p}$
($p=1$ é Manhattan, $p=2$ é Euclidiana); para atributos categóricos, a
distância de Hamming (conta divergências); para vetores esparsos/texto,
similaridade de cosseno. Nossa grade testou só Euclidiana e Manhattan,
coerente com atributos majoritariamente numéricos. Manhattan venceu; é
menos sensível do que a Euclidiana a diferenças grandes concentradas em
poucos atributos (não eleva ao quadrado).

### Pré-processamento e classificação em geral

**Quais os tipos de pré-processamento? Quais vocês usaram?**
Limpeza (ausentes, ruído), integração (múltiplas fontes), redução (menos
atributos/amostras) e transformação (normalização, codificação). Usamos:
verificação de ausentes (não havia), redução via seleção de atributos
(55→26) e remoção de vazamentos, transformação via z-score e codificação
do TLD por frequência.

**O que é discretização? Vocês discretizaram algum atributo?**
Converter um atributo numérico contínuo em categórico (faixas/*bins*):
*equal-width* (intervalos de mesma largura), *equal-frequency* (mesma
quantidade de pontos por intervalo) ou por agrupamento (k-means, que tende a
gerar os *bins* mais coerentes com a densidade real). Pode ser supervisionada
(usa a classe para cortar) ou não. Não discretizamos nenhum atributo: os
10 modelos usados lidam bem com atributos contínuos (inclusive as árvores,
que "discretizam" implicitamente ao escolher limiares de corte), e manter a
granularidade original preserva informação.

**Que técnicas de codificação de atributos categóricos existem?**
*One-hot* (uma coluna binária por categoria; explode em dimensionalidade
com muitas categorias), ordinal (mapeia para inteiros, só correto se houver
ordem real), codificação por frequência/contagem (a que usamos no TLD),
*target encoding* (média do rótulo por categoria; arriscado, vaza
informação se não for calculado só no treino). Escolhemos frequência para o
TLD porque preserva um sinal de relevância prática sem gerar centenas de
colunas esparsas como o one-hot geraria.

**Como tratariam valores ausentes, se houvesse?**
Opções clássicas: descartar amostras/atributos muito incompletos; imputar
com média/mediana/moda (calculadas no treino); imputação por modelo; ou
criar um indicador de ausência. A PhiUSIIL veio completa, e declaramos isso
explicitamente no relatório.

**Explique o dilema viés-variância. Onde ele aparece no seu trabalho?**
Viés alto = modelo rígido que erra por hipóteses fortes (Naïve Bayes com a
independência violada); variância alta = modelo flexível que muda muito com
o treino (árvore sem limite de profundidade). Ensembles atacam a variância
(bagging) e o viés (boosting), e os resultados mostram isso: RF/XGBoost
superam a árvore isolada, e o NB fica atrás de todos.

**O que é generalização e como vocês a mediram?**
Capacidade de acertar em dados nunca vistos. Medimos com três protocolos
(holdout, 5-fold estratificado, bootstrap 0,632), verificamos gap
treino-teste ≤ 0,0012 e confirmamos que a ordenação dos modelos se mantém
nos três protocolos.

---

## 7. Limitações e produção

**Isso funcionaria em produção/tempo real?**
Com ressalvas: os atributos de conteúdo exigem baixar e analisar a página,
caro para filtragem em tempo real. Caminhos: usar só atributos de URL
(aceitando mais erro), ou arquitetura em duas fases (URL filtra rápido,
conteúdo confirma os suspeitos).

**O modelo envelhece? (concept drift)**
Sim, phishing evolui. Por isso os trabalhos futuros incluem validação
temporal: treinar no passado, testar no presente, para medir a degradação.
A base é um retrato de um período; em produção seria preciso retreinar
periodicamente.

**Por que não deep learning mais pesado (transformers sobre a URL)?**
Escopo: o objetivo era comparar famílias clássicas com protocolo rigoroso
sobre atributos tabulares. Com acurácia já em 0,9999, modelos maiores não
teriam espaço mensurável para melhorar nesta base; em bases mais difíceis
(só URL, temporais) seria uma extensão natural.

**Qual a principal fraqueza do trabalho, na sua visão?**
A alta separabilidade da base (comprime as
diferenças entre modelos) e a baixa sensibilidade dos testes pareados com 5
folds. Ambas estão declaradas nas conclusões, com os caminhos de mitigação
nos trabalhos futuros.

---

## 8. Cheat sheet de fórmulas

- Acurácia: $\frac{TP+TN}{P+N}$ · Taxa de erro: $\frac{FP+FN}{P+N} = 1 - acc$
- Precisão: $\frac{TP}{TP+FP}$ · Recall/TPR: $\frac{TP}{P}$ ·
  Especificidade/TNR: $\frac{TN}{N}$ · FPR: $\frac{FP}{N}$
- $F_1 = \frac{2PR}{P+R}$ · $F_\beta = \frac{(1+\beta^2)PR}{\beta^2 P + R}$
  ($P$ = precisão, $R$ = recall)
- Kappa: $\kappa = \frac{p_o - p_e}{1 - p_e}$
- Custo-sensível (nosso): minimizar $5 \cdot FN + 1 \cdot FP$ · acurácia
  sensível a custo: $A = \frac{\sum_i c_i n_i a_i}{\sum_i c_i n_i}$
- Macro/micro: $B_{macro} = \frac{1}{q}\sum_\lambda B_\lambda$ ·
  $B_{micro} = B(\sum_\lambda tp_\lambda, \sum_\lambda tn_\lambda,
  \sum_\lambda fp_\lambda, \sum_\lambda fn_\lambda)$
- z-score: $z = \frac{x - \mu}{\sigma}$ · min-max:
  $x' = \frac{x - x_{min}}{x_{max} - x_{min}}$
- Manhattan: $d = \sum_i |x_i - y_i|$ · Euclidiana:
  $d = \sqrt{\sum_i (x_i - y_i)^2}$ · Minkowski:
  $d = \left(\sum_i |x_i-y_i|^p\right)^{1/p}$ ($p{=}1$ Manhattan, $p{=}2$
  Euclidiana)
- Entropia: $H = -\sum_c p_c \log_2 p_c$ · Ganho:
  $H(S) - \sum_v \frac{|S_v|}{|S|} H(S_v)$ · Gini: $1 - \sum_c p_c^2$
- Bootstrap 0,632: $Acc = \frac{1}{k}\sum_{i=1}^{k} (0{,}632\,Acc_{oob,i} +
  0{,}368\,Acc_{treino,i})$; $1 - e^{-1} \approx 0{,}632$
- MSE: $\frac{1}{n}\sum_i (p_i-a_i)^2$ · MAE: $\frac{1}{n}\sum_i |p_i-a_i|$
- Friedman (nosso resultado): $\chi^2 = 41{,}41$, $p < 0{,}001$; ranks:
  XGBoost 1,6 · MLP 2,4 · AdaBoost 3,2 · NB 10,0
