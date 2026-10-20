# Fichamento - Cap. 4: Modelos

- **Obra:** VALENTE, Marco Tulio. *Engenharia de Software Moderna: Princípios e Práticas para Desenvolvimento de Software com Produtividade*. 2020. Cap. 4 (versão HTML, engsoftmoderna.info).
- **Epígrafe:** "All models are wrong, but some models are useful. So the question you need to ask is not 'Is the model true?' (it never is) but 'Is the model good enough for this particular application?'" - George Box.
- **Estrutura:** 4.1 Modelos de Software · 4.2 UML · 4.3 Diagramas de Classes · 4.4 Diagramas de Pacotes · 4.5 Diagramas de Sequência · 4.6 Diagramas de Atividades.

## Ideia central

**Modelos** são representações simplificadas de um sistema, intermediárias entre requisitos e código. O capítulo apresenta UML não como blueprint ou linguagem de programação, mas no **uso como esboço** (Fowler): diagramas leves, feitos por desenvolvedores para comunicação. São descritos quatro diagramas, **classes** e **pacotes** (estáticos), **sequência** e **atividades** (dinâmicos), com apenas o subconjunto de notação realmente usado na prática.

## Resumo por seção

### 4.1 Modelos de Software

- **Modelos** preenchem a lacuna entre requisitos ("o que", próximo do usuário) e código (concreto, executável): são mais detalhados que requisitos e menos complexos que o código; ajudam no entendimento e na análise de um sistema.
- Analogia: uma engenheira civil faz uma **maquete** da **ponte** e depois um **modelo matemático/físico** para simular e **provar** propriedades (carga máxima, ventos, ondas, terremotos).
- Modelos de software são **menos efetivos**: ao abstrair detalhes, descartam complexidade essencial. Brooks (*Não Existe Bala de Prata*): "A complexidade de um software é uma propriedade essencial e não acidental"; abstraí-la abstrai também a **essência**.
- Box: todo modelo é "errado" (é simplificação); a pergunta certa é se ele é **bom o suficiente para a aplicação em questão**. Modelos de software não são formalismos matemáticos, mas representações gráficas de dimensões do sistema, úteis se não criarmos expectativas irreais.
- Modelos têm maior importância na fase de **projeto (design)**: os requisitos definem o problema; o design concebe a solução, depois implementada com linguagens, frameworks, bancos de dados etc.
- **Aprofundamento (Métodos Formais):** desde os anos 70, usam notação matemática (lógica, teoria de conjuntos, Redes de Petri) para derivar **especificações formais**: precisas, não ambíguas e capazes de **provar propriedades antes da implementação** (ex.: ausência de deadlocks e condições de corrida). Não avançaram como em outras engenharias; pouco usados hoje, talvez com exceção de sistemas de missão crítica.

### 4.2 UML

- **UML** (Unified Modeling Language): notação gráfica para modelar sistemas, sobretudo orientados a objetos. Origens nos anos 80 (auge da OO, C++), quando o Waterfall previa uma longa fase de design: os modelos seriam feitos nessa fase e repassados a programadores.
- 1995: primeira versão, unificando as notações desenvolvidas **de forma independente** por Booch, Rumbaugh e Jacobson; 1997: padrão da **OMG** (organização financiada pela indústria); desenvolvimento comandado por consultores e grandes empresas, como a Rational (depois comprada pela IBM).
- **Ferramentas CASE** (Computer-Aided Software Engineering), inspiradas nas ferramentas CAD, servem para **desenhar** diagramas UML; a necessidade de abrir um diagrama em ferramentas de fabricantes diferentes motivou a padronização. Especificação 2.5.1 tem 796 páginas; o livro cobre só o essencial.
- **Como usar UML (Fowler, UML Distilled):**
  - **UML como blueprint**: visão dos criadores (anos 90): após os requisitos, analistas produzem com ferramentas CASE modelos completos (plantas técnicas), repassados a programadores; adequado a Waterfall e ao Processo Unificado (UP). Cada vez mais raro: métodos ágeis não têm *big design up front*; o design é refinado a cada sprint.
  - **UML como linguagem de programação**: visão da OMG: código gerado pela "compilação" de modelos (**Desenvolvimento Dirigido por Modelos**, MDD). A UML foi expandida e ganhou fama de **pesada e complexa**; mesmo assim a geração de código não se tornou comum na grande maioria dos sistemas.
  - **UML como esboço** (*sketch*): diagramas leves, informais e parciais para comunicar ideias de design entre desenvolvedores; é o uso adotado no livro. Pode ser **Engenharia Avante** (antes de existir código: ex.: antes de implementar uma história do sprint, esboçar as classes e relacionamentos para validar o design) ou **Engenharia Reversa** (código já existe: ex.: dev experiente desenha diagramas para explicar uma funcionalidade a um recém-contratado; "uma figura vale mais do que mil palavras").
  - Esboços não usam ferramentas CASE nem geram código; muitas vezes são desenhados num quadro, fotografados e apagados; usam só um subconjunto da UML.
  - Por que uma notação padronizada em esboços? Para evitar dois extremos: o uso rígido e detalhado da UML e notações *ad hoc* de semântica obscura; além disso, a UML é usada em livros e tutoriais (ex.: padrões de projeto no Cap. 6).
  - Modelos são escritos **por e para desenvolvedores**; documentos de requisitos são escritos por desenvolvedores, mas para serem lidos e verificados pelos usuários.
- **Mundo Real**: Baltes & Diehl (Univ. de Trier), 2º sem. 2013, 394 desenvolvedores de 32+ países (54% Alemanha). Percentuais referem-se a **esboços**: 24% feitos no mesmo dia da resposta e 39% na última semana (esboços são frequentes); 58% arquivados (6% papel, 42% digital, 10% ambos), pois carregam informação útil; 40% em papel, 18% em quadro, 39% em computador; finalidades: 52% design da **arquitetura**, 48% novas funcionalidades, 46% explicar tarefa a outro dev, 45% analisar requisitos, 44% entender tarefa (múltipla escolha); **48% tinham algum elemento de UML** e **9% eram integralmente UML** → estudar UML para modelos informais e parciais, não blueprints.
- **Diagramas Estáticos (ou Estruturais)**: classes, pacotes: estrutura do sistema; informação disponível em tempo de compilação, que só muda se o modelo mudar. **Diagramas Dinâmicos (ou Comportamentais)**: sequência, atividades: visão de tempo de execução; execuções diferentes (entradas, opções) produzem comportamentos diferentes. Casos de uso foram vistos no Cap. 3.
- **Aviso:** o livro adota a **versão de UML da 3ª edição do UML Distilled (Fowler)**, o primeiro livro sobre UML como esboço: um pequeno subconjunto da UML 2.0, cerca de 20% dos recursos que respondem por 80% do uso prático.

### 4.3 Diagramas de Classes

- Diagramas mais usados da UML. Classe = retângulo com 3 compartimentos: **nome** (em negrito), **atributos** (`- privado`, `+ público`; opcionalmente tipo), **métodos** (parâmetros e tipo de retorno). Três relacionamentos: **associação**, **herança**, **dependência**.
- Exemplo-base: `Pessoa` (`- nome`, `- sobrenome`, `- fone`; `+ setPessoa`, `+ getPessoa`) e `Fone` (`- codigo`, `- numero`, `- celular`; `+ setFone`, `+ getFone`, `+ isCelular`).

#### 4.3.1 Associações
- **Associação** A → B quando A tem um atributo do tipo B (`class A { private B b; }`); o **nome do atributo** é escrito na extremidade da seta (lado de B). Ex.: `Pessoa → Fone` com `fone` na ponta.
- Mostrar `fone: Fone` dentro do compartimento ou como seta `Pessoa → Fone` é **semanticamente idêntico**; a seta só deixa a relação visível.
- **Multiplicidade** (quantos objetos o atributo referencia): `1`, `0..1`, `*` (zero ou mais). `0..1` → atributo pode ser `null`; `*` → vetor (`Fone[] fone`). Escolher `0..1` ou `*` depende dos **requisitos** (quem decide são os usuários).
- Multiplicidade na ponta oposta (`*` junto a `Pessoa`) não torna a associação bidirecional: um `Fone` pode ser compartilhado por várias pessoas, mas `Fone` não tem atributo para elas.
- **Associação bidirecional**: setas nas duas pontas. Código: `Pessoa { Fone fone; }` (ponta `0..1`) e `Fone { Pessoa[] dono; }` (ponta `*`).
- Em esboços, omitir visibilidade (+/−) e pequenos erros é aceitável se não prejudicar o propósito do diagrama.
- Aprofundamento: pelo padrão UML, associação sem setas é navegável nos dois sentidos; Génova et al.: "não conseguimos mais distinguir entre associações bidirecionais e associações sem especificação de navegabilidade"; por isso o livro usa setas nas duas pontas. **Composição**: a classe de destino não pode existir independentemente da origem; **agregação**: ciclos de vida independentes. O livro não as usa por gerarem confusão (Fowler: "agregação é algo estritamente sem sentido; portanto, eu recomendo que você ignore esse conceito em seus diagramas").

#### 4.3.2 Herança
- Seta com **ponta não preenchida** da subclasse para a classe base (ex.: `PessoaFisica` (cpf) e `PessoaJuridica` (cnpj) → `Pessoa`); subclasses herdam atributos e métodos e podem adicionar membros.

#### 4.3.3 Dependências
- **Seta tracejada** A ⇢ B: A usa B **sem associação nem herança** (ex.: parâmetro, variável local ou exceção lançada do tipo B). Relação **menos forte** que associação e herança.
- Pode ser rotulada com o tipo entre `<< >>`: `<<create>>` (A instancia objetos de B), `<<call>>` (A chama métodos de B).
- Exemplos: `MinhaClasse ⇢ java.util.Stack` (variável local em `metodoX`); `ShapeFactory ⇢<<create>> Shape`. Em esboços, mostram-se só as dependências mais importantes.

### 4.4 Diagramas de Pacotes

- Modelo de mais alto nível: só grupos de classes (pacotes) e dependências entre eles. Pacote = retângulo só com o nome, com uma **aba (trapézio)** no topo.
- **Uma única seta, sempre tracejada**, que representa qualquer relacionamento (associação, herança ou dependência), com semântica diferente da seta tracejada em diagramas de classes. P1 ⇢ P2 mesmo que só 1 de 100 classes de P1 use 1 de 100 classes de P2 (a seta não informa quantidade).
- Exemplo: `MobileView`, `WebView`, `BusinessLayer`, `Persistence`. Views ⇄ BusinessLayer (**bidirecional**: BusinessLayer notifica as Views de eventos); só BusinessLayer ⇢ Persistence.

### 4.5 Diagramas de Sequência

- Diagrama dinâmico: modela **objetos** (não classes) e quais métodos são executados em um cenário. Objetos = retângulos com o nome, na primeira linha (ex.: `a1`, `b1`).
- Linha vertical **tracejada** = objeto inativo; **retângulo** (ativação) = método em execução; um objeto pode ativar e desativar várias vezes. **Chamada** = seta horizontal com o nome do método; **retorno** = seta tracejada com o objeto retornado, omitida se o retorno for `void` ou irrelevante.
- **Auto-chamada** (`this`): gera um **novo retângulo de ativação aninhado**, que sai do retângulo do método chamador. Ex.: `main` cria `A` e chama `a.f()`; `f()` chama `g()` → retângulo de `g` aninhado sobre o de `f`.
- Exemplos: (1) `a1`/`b1` mostrando chamada, ativação e retorno (retorno de `g` omitido); (2) classe `A` com `f()` → `this.g()`; (3) **caixa eletrônico**: cliente solicita um depósito (a introdução da seção fala em "retirada").
- Esboço: evite muitos objetos, pois o diagrama fica complexo e pode não caber numa folha ou tela.

### 4.6 Diagramas de Atividades

- Representam, em alto nível, um processo ou fluxo de execução; parecidos com fluxogramas, mas com suporte a **concorrência**. Principais elementos: **ações** (retângulos) e elementos de **controle**, os nodos que definem a ordem de execução das ações (inicial, decisão, merge, fork, join, final).
- Semântica: imagina-se uma **ficha (token)** que percorre os nodos: forks multiplicam fichas (processos paralelos); joins as absorvem (sincronização); o nodo final encerra tudo ao receber uma ficha.
  - **Nodo Inicial:** círculo preto cheio; cria a ficha e a repassa ao seu único fluxo de saída; não tem fluxo de entrada.
  - **Ações:** retângulos de cantos arredondados; um único fluxo de entrada e um único de saída: executam quando a ficha chega e, ao terminar, a repassam adiante.
  - **Decisões:** losango com uma entrada e várias saídas rotuladas com **guardas** `[condição]`, `[else]`; só uma saída é seguida.
  - **Merges:** losango com várias entradas e uma saída; reúne fluxos alternativos (exclusivos); não espera.
  - **Forks:** barra grossa com uma entrada e várias saídas; **multiplicador de fichas**: inicia fluxos **paralelos/concorrentes**.
  - **Joins:** barra grossa com várias entradas e uma saída; **sorvedouro de fichas**, **sincroniza**: espera fichas em todos os fluxos de entrada e emite uma única.
  - **Nodo Final:** círculo preto com borda (alvo); pode ter vários fluxos de entrada e nenhum de saída; quando uma ficha chega a qualquer um deles, toda a execução do diagrama termina.
- Exemplo: processo após o usuário fechar uma compra em uma **loja virtual** (produtos já no carrinho).
- **Aprofundamento:** alternativas para modelar fluxos:
  - **Fluxogramas**: criados junto com os primeiros programas para computadores modernos; modelam apenas processos **sequenciais** (diagramas de atividades acrescentam forks/joins).
  - **Redes de Petri**: Carl Adam Petri (matemático alemão), 1962, para sistemas concorrentes; também usam fichas; definição **mais formal**, enquanto diagramas de atividades são mais simples e fáceis de entender.
  - **BPMN** (Business Process Model and Notation): iniciado nos anos 2000; notação **mais amigável** que diagramas de atividades para processos de negócio, para que **analistas de negócio** possam ler, interpretar e validar os diagramas.

## Conceitos e termos em destaque

| Termo | Definição resumida | Seção |
|-------|--------------------|-------|
| Modelos | Representações entre requisitos e código: mais detalhadas que requisitos, menos complexas que código | 4.1 |
| Métodos Formais; especificações formais | Notação matemática (anos 70) para especificações precisas, não ambíguas, que provam propriedades antes da implementação; pouco usados (talvez em missão crítica) | 4.1 |
| Ferramentas CASE | Ferramentas para desenhar diagramas UML (inspiradas em CAD); motivaram a padronização | 4.2 |
| UML como blueprint / linguagem de programação / esboço | Três usos (Fowler); o livro adota esboço | 4.2 |
| Desenvolvimento Dirigido por Modelos | Modelos compilados em código (MDD) | 4.2 |
| Engenharia Avante / Engenharia Reversa | Modelo → código / código → modelo | 4.2 |
| Diagramas Estáticos (Estruturais) / Dinâmicos (Comportamentais) | Classes, pacotes / sequência, atividades | 4.2 |
| Versão de UML da 3ª ed. do UML Distilled | Subconjunto da UML 2.0 adotado pelo livro (20% dos recursos, 80% do uso); 1º livro sobre esboços | 4.2 |
| Associação; multiplicidade; associação bidirecional | Atributo-referência; 1, 0..1, *; setas nos dois lados | 4.3.1 |
| Herança | Seta de ponta não preenchida, da subclasse para a base | 4.3.2 |
| Dependência | Tracejada; uso sem associação nem herança (parâmetro, variável local, exceção); `<<create>>`, `<<call>>` | 4.3.3 |
| Ações; controle | Passos do processo; nodos que definem a ordem de execução das ações | 4.6 |
| Nodo Inicial, Ações, Decisões, Merges, Forks, Joins, Nodo Final | Elementos do diagrama de atividades, definidos pela ficha (token) | 4.6 |
| Fluxogramas, Redes de Petri, BPMN | Fluxogramas: sequenciais; Petri: mais formal, também com fichas; BPMN: mais amigável, para analistas de negócio | 4.6 |

## Citações para guardar

- George Box: "All models are wrong, but some models are useful. [...] the question [...] is 'Is the model good enough for this particular application?'" (epígrafe)
- Brooks (*Não Existe Bala de Prata*): "A complexidade de um software é uma propriedade essencial e não acidental. Portanto, representações de uma entidade de software que abstraem sua complexidade normalmente também abstraem sua essência." (4.1)
- Fowler: "agregação é algo estritamente sem sentido; portanto, eu recomendo que você ignore esse conceito em seus diagramas" (4.3.1).
- Génova et al.: associações sem setas podem "introduzir ambiguidade na notação gráfica, porque não conseguimos mais distinguir entre associações bidirecionais e associações sem especificação de navegabilidade" (4.3.1).

## Exercícios de fixação

| Q | Seção | Resposta resumida |
|---|-------|-------------------|
| 1 | 4.2 "Como usar UML?" | Classificação de Fowler. **Blueprint**: visão dos criadores (anos 90); após os requisitos, analistas fazem com ferramentas CASE modelos completos e detalhados, repassados a programadores; adequado a Waterfall/UP; cada vez mais raro porque métodos ágeis não têm *big design up front* (design refinado a cada sprint). **Linguagem de programação**: visão da OMG; código gerado pela "compilação" de modelos (MDD); a UML foi expandida e ficou pesada e complexa, mas a geração de código não se tornou comum. **Esboço**: diagramas leves, informais e parciais para comunicação entre desenvolvedores (Engenharia Avante/Reversa), sem CASE nem geração de código (quadro, foto, apaga); uso adotado no livro, que evita tanto o rigor excessivo quanto notações *ad hoc*; confirmado por Baltes & Diehl (48% dos esboços com algum elemento UML). |
| 2 | 4.2 "Como usar UML?" (UML como esboço: Engenharia Avante / Reversa) | **Avante**: antes de existir código; ex.: uma história foi alocada ao sprint; antes de implementá-la, os desenvolvedores esboçam no quadro as principais classes e relacionamentos para discutir alternativas e validar o design. **Reversa**: o código já existe; ex.: um dev experiente desenha o diagrama de classes de uma funcionalidade implementada para explicá-la a um recém-contratado ("uma figura vale mais do que mil palavras"), mais fácil que explicar linha a linha. Objetivo: comunicar, não produzir modelos completos. |
| 3 | 4.3.1-4.3.3 | (1) Linha com setas nas duas pontas `ContaBancaria` ↔ `Cliente`: na ponta de `Cliente`, `1` e `cliente`; na ponta de `ContaBancaria`, `*` e `contas` (`ContaBancaria { Cliente cliente; }`, `Cliente { ContaBancaria[] contas; }`). (2) `ContaPoupanca`, `ContaSalario` → `ContaBancaria` com seta de herança (ponta não preenchida). (3) `ContaBancaria` ⇢ `BancoDados` (tracejada: variável local, nem atributo nem herança). (4) Linha entre `Produto` e `ItemPedido` com seta apenas na ponta de `ItemPedido` (só Produto navega até seus itens): na ponta de `ItemPedido`, `*` e `itens`; na ponta de `Produto` (sem seta), `1`; `Produto` tem `ItemPedido[] itens` e `ItemPedido` não tem atributo `Produto`; o `1` na ponta oposta não cria navegabilidade (como `*` em `Pessoa` no exemplo `Pessoa → Fone`). (5) `Aluno`: `- nome`, `- matricula`, `- curso`; `+ getCurso()`, `+ cancelaMatricula()`. |
| 4 | 4.3.1 (multiplicidades) + Aprofundamento de 4.3.1 (composição) | `RevistaCientifica` (`- titulo`, `- issn`, `- periodicidade`) → `Edicao` (`- numero`, `- volume`, `- data`): `*` e `edicoes` na ponta de `Edicao`, `1` na de `RevistaCientifica`. `Edicao` → `Artigo` (`- titulo`, `- autor`): `10..15` e `artigos` na ponta de `Artigo`, `1` na de `Edicao`. `10..15` estende as multiplicidades do texto (1, 0..1, *). A multiplicidade `1` expressa a associação de cada edição a uma única revista e de cada artigo a uma única edição. Isso atende à exclusividade do enunciado, mas **não implica composição**: a dependência de ciclo de vida discutida no aprofundamento de 4.3.1 é uma condição distinta, que não é representada apenas por `1`. |
| 5 | 4.3.3 e 4.3.2 | (a) `HelloWorldSwing` ⇢ `JFrame` (dependência: `main` só declara variável local do tipo `JFrame`; sem atributo nem herança); rótulo `<<create>>` opcional, pois `main` instancia `JFrame`. (b) `HelloWorldSwing` → `JFrame` com seta de herança (`extends`); a instanciação de `HelloWorldSwing` no próprio `main` não precisa ser modelada (em esboços, só dependências importantes). |
| 6 | 4.5 | Objetos `a`, `b`, `c` no topo. (0) Mensagem de entrada `m5()` → `a` (ativa até o fim). (1) `a → b: m2()`. (2) `b → c: m1()` (c ativa/desativa). (3) `b → b: m3()` (`this`) = novo retângulo aninhado sobre a ativação de `m2`. (4) Dele, `b → c: m1()`. (5) Termina `m3` aninhado e depois `m2`. (6) `a → b: m3()` (nova ativação, não aninhada) → (7) `b → c: m1()`. (8) `a → b: m4()` (ativação curta, sem chamadas). (9) Termina `m5`. `c` ativado 3 vezes; retornos tracejados podem ser omitidos (métodos `void`). |
| 7 | 4.6 | Merge: losango que junta fluxos alternativos (após decisão); segue assim que um chegar. Join: barra que junta fluxos paralelos (após fork); espera todos chegarem (sincronização). |
| 8 | 4.6 | O diagrama usa um join (barra) para reunir os dois ramos de uma decisão (`[guarda]`/`[else]`). Como só um ramo executa, o join nunca receberia os dois fluxos e o processo travaria. Correção: substituir a barra por um merge (losango com duas entradas e uma saída). |

Os diagramas descritos a seguir completam as respostas da tabela. As setas de associação seguem a convenção do capítulo: uma seta em cada sentido navegável. A multiplicidade junto a uma classe informa quantas instâncias dela podem se associar a uma instância da classe na outra ponta.

### Q3 - Classes e relacionamentos

Itens 1-3: associação bidirecional entre conta e cliente, herança das duas modalidades de conta e dependência de banco de dados. As setas de herança apontam das subclasses para a classe base; a dependência por variável local é tracejada.

*Figura (itens 1-3): ContaBancaria associa-se a um Cliente, Cliente navega para várias contas; ContaPoupanca e ContaSalario herdam de ContaBancaria, que depende de BancoDados.*

Item 4: somente `Produto` navega até `ItemPedido`. O `1` junto a `Produto` registra a multiplicidade, sem criar navegabilidade de volta.

*Figura (item 4): Produto aponta para zero ou mais ItemPedido; cada ItemPedido está associado a exatamente um Produto.*

Item 5: atributos privados e métodos públicos de `Aluno`. Os tipos não foram especificados no enunciado, por isso foram omitidos.

*Figura (item 5): Aluno com nome, matricula e curso privados; getCurso e cancelaMatricula públicos.*

### Q4 - Revista científica

O diagrama usa associações simples. A navegabilidade descendente é uma escolha de modelagem, pois o enunciado não a fixa. A exclusividade é expressa pelas multiplicidades `1`; cada edição contém de 10 a 15 artigos. Não se presume uma regra de destruição conjunta dos objetos.

*Figura: RevistaCientifica possui várias Edicao; cada Edicao possui de 10 a 15 Artigo. Cada edição pertence a uma revista, e cada artigo a uma edição.*

### Q5 - HelloWorldSwing

No caso (a), a criação de `JFrame` ocorre por uma variável local: há dependência. No caso (b), `extends JFrame` estabelece herança.

*Figura: no caso (a), HelloWorldSwing tem dependência create para JFrame; no caso (b), tem relação de herança para JFrame.*

### Q6 - Sequência de chamadas

A ativação aninhada de `b` corresponde à chamada `this.m3()` dentro de `m2()`. Depois que `m2()` termina, `a` faz outra chamada a `b.m3()`, agora com uma nova ativação. Ao todo, `c.m1()` é executado três vezes. A seta de entrada representa a chamada `a.m5()` solicitada pelo enunciado.

*Figura: sequência de a.m5, com b.m2, autochamada b.m3, nova chamada b.m3 por a e b.m4; c.m1 é chamado três vezes.*

### Q8 - Correção do diagrama de atividades

Substitui-se o **join** por um **merge** em losango. Como a decisão envia uma ficha para apenas um ramo, não há duas fichas para sincronizar. O merge permite que a única ficha siga para a continuação.

*Figura: decisão com saídas guarda e else, duas ações alternativas e um merge que reúne os ramos e segue sem esperar ambos.*

## Referências

- BOOCH; RUMBAUGH; JACOBSON. *The UML User Guide*. 2005.
- FOWLER, Martin. *UML Distilled*. 2003.
- LARMAN, Craig. *Applying UML and Patterns*. 2004.
