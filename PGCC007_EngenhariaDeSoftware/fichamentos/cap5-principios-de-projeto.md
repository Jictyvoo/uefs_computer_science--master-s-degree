# Fichamento - Cap. 5: Princípios de Projeto

- **Obra:** VALENTE, Marco Tulio. *Engenharia de Software Moderna: Princípios e Práticas para Desenvolvimento de Software com Produtividade*. 2020. Cap. 5 (versão HTML, engsoftmoderna.info).
- **Epígrafe:** "The most fundamental problem in computer science is problem decomposition: how to take a complex problem and divide it up into pieces that can be solved independently." - John Ousterhout.
- **Estrutura:** 5.1 Introdução · 5.2 Integridade Conceitual · 5.3 Ocultamento de Informação · 5.4 Coesão · 5.5 Acoplamento · 5.6 SOLID e Outros Princípios · 5.7 Métricas de Código Fonte.

## Ideia central

**Projeto de software** é a decomposição de um sistema em partes (classes, módulos) que possam ser desenvolvidas e entendidas de forma independente, controlando a **complexidade**. O capítulo apresenta quatro **propriedades** de um bom projeto (**integridade conceitual**, **ocultamento de informação**, **coesão alta** e **acoplamento baixo**) e depois **princípios** que ajudam a alcançá-las: os cinco **SOLID** (SRP, Aberto/Fechado, Liskov, ISP, DIP), **Prefira Composição a Herança** e **Demeter**. Fecha com **métricas** que tentam quantificar essas propriedades: LOC, LCOM, CBO e complexidade ciclomática.

## Resumo por seção

### 5.1 Introdução

- **Projeto de software** = decompor o problema em partes menores, implementáveis de forma independente e **abstratas**; o objetivo é dominar a **complexidade**. Ousterhout: decompor em partes resolvidas independentemente é o problema fundamental da Computação.
- **Abstração** = representação simplificada de uma entidade, que permite usá-la sem dominar os detalhes de sua implementação; instrumentos clássicos: funções, classes, interfaces, pacotes e bibliotecas. A implementação pode ser complexa, mas só para quem a implementa; para os demais, usar deve ser simples.
- Exemplo: **compilador** decomposto em analisador léxico, sintático (gera a AST), semântico e gerador de código; cada parte expõe uma interface (ex.: `Scanner.next_token()`) e esconde a implementação. Alguém pode implementar o parser sem conhecer os detalhes do scanner.
- Diferença entre **propriedades de projeto** (o que se quer alcançar: integridade conceitual, ocultamento, coesão, acoplamento) e **princípios de projeto** (recomendações que levam às propriedades).
- **Aviso:** foco em **projeto orientado a objetos** (Java, C++, C#, Python, Go, Ruby...); alguns temas valem para linguagens estruturadas (C) ou funcionais (Haskell, Clojure, Erlang), mas sem garantia de cobertura completa.

### 5.2 Integridade Conceitual

- Brooks (*The Mythical Man-Month*, 1975): o sistema não pode ser um amontoado de funcionalidades sem coerência; "Integridade conceitual é a consideração mais importante no projeto de sistemas. É melhor um sistema omitir algumas funcionalidades [...] do que oferecer diversas ideias interessantes, mas independentes e descoordenadas." Em 1995: "Hoje, eu estou mais convencido do que antes."
- Para o **usuário**: quem domina uma parte do sistema se sente confortável em outra. Contraexemplo: tabelas com leiautes diferentes (fonte, negrito, espaçamento), ordenação por coluna em umas e não em outras, valores em reais numas e em dólares noutras. A falta de padronização gera complexidade acidental.
- Risco: projetos por **comitê**: cada grupo emplaca sua funcionalidade → sistema *bloated* ("um camelo é um cavalo projetado por um comitê"). Ter uma autoridade central (um único arquiteto) não faz parte da definição; há só consenso de que decisões importantes não devem ficar com um grande comitê em que cada membro tem um voto.
- Em código (afeta desenvolvedores): *camel case* `notaTotal` × *snake case* `nota_total`; dois frameworks Web (ou duas versões do mesmo); estruturas de dados X e Y para problemas parecidos; endereço do servidor lido de arquivo de configuração em umas funções e passado como parâmetro em outras. Isso dificulta mover um desenvolvedor de uma parte para outra.
- Mundo Real: Roso & Jackson (MIT): num sistema de blogs, posts com "?" no título ofereciam "respostas", parecidas com os "comentários" já existentes; duas funcionalidades com o mesmo propósito confundiam os usuários.

### 5.3 Ocultamento de Informação

- **Parnas, 1972** ("On the Criteria to Be Used in Decomposing Systems into Modules"): "A efetividade de uma determinada modularização depende do critério usado para dividir um sistema em módulos." Critério: classes devem **esconder decisões de projeto sujeitas a mudanças** (requisitos, algoritmos, estruturas de dados).
- **Aviso:** Parnas falava em *módulos*; o capítulo usa **classe** porque ela é a principal unidade de modularização das linguagens modernas, mas o conteúdo vale também para unidades menores (métodos, funções) e maiores (pacotes, componentes).
- Três benefícios: **Desenvolvimento em paralelo** (classes C1...Cn implementadas por desenvolvedores diferentes → menor tempo total); **Flexibilidade a mudanças** (trocar Ci, ex.: lenta, por Ci' sem afetar o resto; troca mais segura, menor risco de bugs em outras classes); **Facilidade de entendimento** (um novo desenvolvedor só precisa entender as classes pelas quais é responsável).
- Mecanismos: **classe** com membros **privados** (implementação) e públicos; o **cliente** é o código externo que chama métodos públicos; a **interface** é o conjunto de métodos públicos e deve ser **estável** (ex.: se `Math.sqrt` passar a lançar exceção para negativos, todo cliente terá de mudar).
- Exemplo: `Estacionamento` v1 tem `public Hashtable<String, String> veiculos` (placa → modelo), manipulada direto pelo `main` (`e.veiculos.put("TCP-7030", "Uno")`), o que equivale ao cliente entrar na cabine e anotar ele mesmo a placa na folha de controle. v2: atributo `private` + `estaciona(String placa, String veiculo)`; a estrutura de dados pode mudar, desde que a assinatura de `estaciona` seja preservada.
- Mundo Real: mandato de Bezos (Amazon, 2002; citado por Fox & Patterson): times devem expor dados e funcionalidades só por **interfaces**; nada de links diretos, leitura direta de BD de outros sistemas, memória compartilhada, globais ou *backdoor*; a tecnologia não importa (HTTP, CORBA, PubSub...); todas as interfaces devem ser projetadas para **uso externo**, sem exceção; "quem não seguir [...] está demitido".
- 5.3.2 **Getters e setters** não garantem ocultamento; são *information leakage* (Ousterhout, Seç. 19.6). Só exponha dados se for imprescindível; nesse caso, getters/setters são **melhores que atributo público**, pois formam uma interface mais estável (ex.: `Aluno.matricula` passar a vir de um BD, ou ganhar dígito verificador no `set`, sem afetar clientes). Também são exigidos por bibliotecas de depuração, serialização e mocks.

### 5.4 Coesão

- Coesão = toda classe implementa uma **única funcionalidade/serviço**; todos os métodos e atributos voltados ao mesmo serviço; um único motivo para modificá-la. Vantagens: facilita implementação, entendimento e manutenção; facilita alocar **um único responsável** pela classe; facilita reúso e teste.
- **Separação de interesses** (*separation of concerns*): cada classe implementa um único **interesse** (*concern*) = qualquer funcionalidade, requisito ou responsabilidade da classe. São equivalentes: ter uma única responsabilidade, implementar um único interesse e ser coesa.
- Exemplo 1: função `sin_or_cos(double x, int op)` que calcula seno ou cosseno, ou seja, duas coisas; criar funções separadas. Exemplo 2: `Stack<T>` com `empty()`, `pop()`, `push(T)`, `size()` é coesa. Exemplo 3: `Estacionamento` com `nome_gerente`, `fone_gerente`, `cpf_gerente`, `endereco_gerente` assume responsabilidade de gestão de pessoal → criar uma classe `Funcionario`.

### 5.5 Acoplamento

- Acoplamento = força (*strength*) da conexão entre duas classes.
- **Acoplamento aceitável** de A para B: A usa **apenas métodos públicos** de B, e a interface de B é **estável** sintática e semanticamente → raras mudanças em B afetam A.
- **Acoplamento ruim**: mudanças em B podem facilmente impactar A, principalmente quando (1) A acessa diretamente arquivo/BD de B; (2) A e B compartilham variável ou estrutura de dados global; (3) a **interface de B é instável** (ex.: métodos públicos renomeados com frequência). Em essência, a dependência **não é mediada por uma interface estável**: quem altera uma global não sabe o impacto; quem altera uma interface sabe que afetará clientes.
- Máxima: "**Maximize a coesão** das classes e **minimize o acoplamento** entre elas". Minimizar ≠ eliminar: é natural depender de serviços básicos (estruturas de dados, E/S); depender de dezenas de classes sugere responsabilidades demais.
- Exemplo 1: `Estacionamento` → `Hashtable` é **aceitável** (só métodos públicos; interface estável da biblioteca Java). Exemplo 2: `B.g()` grava um inteiro em `arq1.db` e `A.f()` o lê → **ruim** (B pode mudar o formato sem avisar A); `B`→`File` é aceitável. Exemplo 3: `A.f(B b)` chama `b.getTotal()` (público) → dependência explícita e **aceitável**.
- Paradoxo: na v1, A não declara nada do tipo B e o acoplamento é ruim; na v2, A tem parâmetro do tipo B e o acoplamento é melhor, pois dá para manter A sem conhecer detalhes de B.
- **Acoplamento estrutural**: A tem referência explícita a B no código (ex.: `Estacionamento`→`Hashtable`); pode ser aceitável ou ruim, conforme a estabilidade da interface. **Acoplamento evolutivo (ou lógico)**: mudanças em B tendem a se propagar para A, mesmo sem referência explícita (ex.: A lê um inteiro de um arquivo gravado por B); representa **acoplamento ruim**.
- Kent Beck (glossário criado quando trabalhava no Facebook): "Dois elementos estão acoplados quando mudanças em um elemento demandam mudanças em um outro elemento", o que equivale ao acoplamento evolutivo. Pode ser **indireto**: configuração de A → *time-out* em B → sobrecarga em C.
- Mundo Real: **episódio do left-pad** (2016): por uma disputa de direitos autorais, um desenvolvedor removeu do npm a biblioteca left-pad (função de 11 linhas que preenche string com brancos à esquerda: `leftPad('foo', 5)`). Milhares de sistemas dependiam dela **indiretamente** (B1→B2→...→Bn→left-pad) e ficaram **fora do ar por algumas horas**, sem saber que estavam acoplados a ela.

### 5.6 SOLID e Outros Princípios de Projeto

- **Princípio de Projeto** = recomendação concreta (nível operacional); **Propriedade de Projeto** = recomendação genérica/tática (integridade, ocultamento, coesão, acoplamento e, na tabela, **extensibilidade**). **Princípios SOLID** (sigla cunhada por Robert Martin e Michael Feathers): **S**ingle Responsibility, **O**pen/Closed, **L**iskov Substitution, **I**nterface Segregation, **D**ependency Inversion. O capítulo também inclui Composição > Herança e Demeter.
- Objetivo comum: não só resolver o problema, mas reduzir/postergar a **degradação da qualidade interna** durante a manutenção, pois requisitos (e tecnologias) mudam com frequência.

Tabela do capítulo:

| Princípio de Projeto | Propriedade de Projeto |
|-----------|-------------------------|
| Responsabilidade Única | Coesão |
| Segregação de Interfaces | Coesão |
| Inversão de Dependências | Acoplamento |
| Prefira Composição a Herança | Acoplamento |
| Demeter | Ocultamento de Informação |
| Aberto/Fechado | Extensibilidade |
| Substituição de Liskov | Extensibilidade |

#### 5.6.1 Responsabilidade Única (SRP)
Cada classe deve ter uma única responsabilidade = um único **motivo para modificá-la**. Corolário: separar **apresentação** (interface com usuário, formato e meio das mensagens) de **regras de negócio** (computações, processamento); por isso há desenvolvedores só de *front-end* e só de *backend*. Exemplo: em `Disciplina`, o método `calculaIndiceDesistencia()` calcula o índice **e** o imprime (`System.out.println`) → solução: `Console.imprimeIndiceDesistencia(Disciplina disciplina)` chama `disciplina.calculaIndiceDesistencia()`, que passa a **retornar `double`**; a classe de negócio pode ser reusada com interface gráfica, web ou celular.

#### 5.6.2 Segregação de Interfaces (ISP)
Interfaces devem ser **pequenas, coesas e específicas para cada tipo de cliente**; clientes não devem depender de métodos que não usam. Violação: interface com métodos Mx (usados só por clientes Cx) e My (só por Cy) → quebrar em duas. Exemplo: `Funcionario` com `getSalario()`, `getFGTS()` (só CLT) e `getSIAPE()` (só públicos) → `Funcionario` fica com `getSalario()`; `FuncionarioCLT extends Funcionario` (`getFGTS`) e `FuncionarioPublico extends Funcionario` (`getSIAPE`). Caso particular do SRP para interfaces.

#### 5.6.3 Inversão de Dependências (DIP) → "Prefira Interfaces a Classes"
Clientes devem depender prioritariamente de **abstrações** (interfaces), não de implementações concretas (classes), porque interfaces são **mais estáveis**; "inverter" = trocar a dependência de classes concretas por dependência de interfaces. Se o cliente se acopla a I (e não a C1), fica imune à troca de C1 por C2. Exemplo 1: `C1` e `C2 implements I`; `Cliente(I i)` trabalha com ambos (`new Cliente(c1)`, `new Cliente(c2)`) sem conhecer a classe concreta. Exemplo 2: `f()` cria `ProjetorLG` e chama `g(Projetor projetor)`; se amanhã for `ProjetorSamsung`, `g` continua válido. Exemplo 3: declarar variáveis, parâmetros e atributos como `List` (e não `ArrayList`, `LinkedList`, `Vector`).

#### 5.6.4 Prefira Composição a Herança
- **Herança de classes** (`class A extends B`, envolve reúso de código) × **herança de interfaces** (`interface I extends J`, não envolve reúso de código e não suscita preocupações): a crítica é à primeira. Na herança de classes a subclasse tem acesso a detalhes de implementação da superclasse (**reúso caixa-branca**).
- Histórico: nos anos 80, herança foi vista como "bala de prata" do reúso (hierarquias profundas = bom projeto); com o tempo, viu-se que traz problemas de manutenção pelo forte acoplamento subclasse-superclasse. Gamma et al.: "Herança expõe para subclasses detalhes de implementação das classes pai. Logo, frequentemente diz-se que herança viola o encapsulamento das classes pai."
- **Composição** (A possui um atributo do tipo B) = **reúso caixa-preta**. O princípio não proíbe herança: entre duas soluções, a por composição normalmente é melhor.
- Exemplo: `Stack extends ArrayList` é ruim porque (1) uma pilha não "é-um" `ArrayList` e (2) herdaria métodos como `get` e `set`, fora da especificação de pilhas; melhor `Stack` com `private ArrayList elementos`. Composição não é estática: `Stack(List elementos)` aceita `ArrayList` ou `Vector`, e tipar como `List` aplica também Prefira Interfaces a Classes.
- O padrão **Decorador** (cap. 6) ajuda a trocar uma solução baseada em herança por uma baseada em composição.
- Linguagens mais recentes, como **Go** e **Rust**, não incluem suporte a herança.

#### 5.6.5 Demeter / Princípio do Menor Conhecimento
Nome: grupo de pesquisa Demeter, Northeastern University (Boston), final dos anos 80. Um método só deve chamar métodos: (1) da própria classe; (2) de objetos passados como parâmetro; (3) de objetos que ele cria; (4) de atributos da classe. Fale só com os "amigos", não com os "amigos dos amigos". Violação: `p.getX().getY().getZ().doSomething()`: os objetos intermediários são só "passagem" e expõem estado interno sujeito a mudança; se um "elo" mudar, o cliente quebra. Exemplo (David Bock): jornaleiro faz `Carteira carteira = cliente.getCarteira(); if (carteira.getValorTotal() >= preco) carteira.debita(preco);` (viola Demeter) → solução: `try { cliente.pagar(preco); } catch (ExcecaoValorInsuficiente e) {...}`; o jornaleiro nem sabe que existe carteira. Preserva o ocultamento de informação.

#### 5.6.6 Aberto/Fechado (Meyer)
(Bertrand Meyer, anos 80.) Classes devem ser **abertas para extensão, fechadas para modificação**: o projeto prevê extensões e customizações sem editar o código fonte, via herança, funções de mais alta ordem (lambdas) e padrões de projeto (Abstract Factory, Template Method, Strategy). Exemplo 1: `Collections.sort(nomes)` ordena alfabeticamente; com um `Comparator` por tamanho, `Collections.sort(nomes, comparador)` dá `[ze, joao, maria, alexandre]` sem mudar `Collections`. Exemplo 2: `calcTotalBolsas` com `instanceof AlunoGrad`/`AlunoMestrado` viola o princípio: criar `AlunoDoutorado` obriga a alterar a função (solução usual: polimorfismo, `aluno.getBolsa()`). Limite: o projetista precisa **antecipar** os pontos de extensão; `sort` é aberto ao critério, mas não ao algoritmo (versão de MergeSort); por esse critério não atende ao princípio.

#### 5.6.7 Substituição de Liskov
(Barbara Liskov, MIT, Turing 2008.) Regras para redefinir métodos da classe base em subclasses: em `f(A a) { a.g(); }`, chamado com `B1`, `B2`, ..., `Bn`, as redefinições de `g()` **não podem violar o contrato** da implementação original; são condições **semânticas, não sintáticas**; a substituição não deve afetar o comportamento do cliente. Formalização usual: subclasses não devem fortalecer pré-condições nem enfraquecer pós-condições. Exemplo 1: o contrato de `getPrimo(n)` em `NumeroPrimo` é 1 ≤ n ≤ 1 milhão; uma subclasse que só calcula primos até 900 mil viola o princípio. Exemplo 2: `class B extends A` redefine `soma(a, b)` concatenando (`Integer.parseInt("1" + "2")`), e `a.soma(1,2)` em `Cliente.f(A a)` "pode retornar 3 ou 12". Herança define relação "é-um".

### 5.7 Métricas de Código Fonte

- Métricas quantificam tamanho, coesão, acoplamento e complexidade a partir do código fonte, para avaliar o projeto de forma mais objetiva. Monitorar por métricas **não é prática comum**: coesão e acoplamento têm subjetividade, e a interpretação **depende de contexto** (domínio, e até a classe). Há ferramentas e plugins de IDE.
- **Tamanho: linhas de código (LOC)**: informar o que foi contado (comentários, brancos). LOC não mede produtividade: 1 KLOC × 5 KLOC no mês não é "5× mais produtivo" (complexidades diferentes). Ken Thompson (via Eric Raymond, p. 24): "Um dos dias mais produtivos da minha vida foi quando eu deletei 1.000 linhas de código de um sistema." Métricas não devem ser **meta** (meta de LOC incentivaria código duplicado). Outras métricas de tamanho: nº de métodos, atributos, classes e pacotes.
- **Coesão: LCOM** (*Lack of Cohesion between Methods*; Chidamber & Kemerer, 1991; versão LCOM1): M(C) = pares não ordenados de métodos; A(f) = atributos acessados por f; LCOM(C) = número de pares cujos A(f1) e A(f2) são **disjuntos** (interseção vazia). Quanto maior, menos coesa. Pressuposto: numa classe coesa, todo par de métodos acessa ao menos um atributo comum. Exemplo do texto: m1 {a1,a2}, m2 {a1,a3}, m3 {a3} → só (m1,m3) é disjunto → LCOM = 1. **Ignorar** construtores (tendem a ter atributos em comum com a maioria dos métodos) e getters/setters (o contrário). Mede **falta** de coesão porque, por convenção, métricas são "quanto maior, pior", e coesão é exceção. Há LCOM2, LCOM3...: informe a versão usada.
- **Acoplamento: CBO** (*Coupling Between Objects*; C&K): número de classes das quais A depende de forma sintática/estrutural. A depende de B quando: (1) A chama um método de B; (2) A acessa um atributo público de B; (3) A herda de B; (4) A declara uma variável local, um parâmetro ou um tipo de retorno do tipo B; (5) A captura uma exceção do tipo B; (6) A levanta uma exceção do tipo B; (7) A cria um objeto do tipo B. Mede **acoplamento estrutural** apenas. Exemplo do texto: `class A extends T1 implements T2 { T3 a; T4 metodo1(T5 p) throws T6 { T7 v; } void metodo2() { T8 obj = new T8(); ... catch (T9 e) } }` → CBO = 9. Pelo exemplo, atributos (`T3 a`) e implementação de interfaces (`implements T2`) também entram na contagem, embora não apareçam explicitamente na lista. Cada tipo distinto conta uma vez. Não distingue dependências estáveis (ex.: `String`) de classes instáveis da aplicação.
- **Complexidade Ciclomática (CC)** (McCabe, 1976; "Complexidade de McCabe"): definida sobre o **grafo de fluxo de controle** (nodos = comandos; arestas = fluxos), usando o número ciclomático; forma simples: número de comandos de **decisão** (`if`, `while`, `case`, `for` etc.) **+ 1**; mínimo = 1 (código sem decisões); McCabe sugere 10 como limite superior "razoável, mas não mágico".
- Classitis (exercício 3, Ousterhout): proliferação de classes pequenas, cada uma simples, mas o sistema todo fica complexo pelo excesso de acoplamento e pelo esforço de entender muitas unidades.

## Conceitos e termos em destaque

| Termo | Definição resumida | Seção |
|-------|--------------------|-------|
| Projeto de software; complexidade; abstrações | Decompor o sistema em abstrações para controlar a complexidade | 5.1 |
| Propriedades de projeto × princípios de projeto | Objetivos × recomendações | 5.1, 5.6 |
| Projeto orientado a objetos | Foco do capítulo (classes, interfaces) | 5.1 |
| Integridade conceitual | Conjunto coerente de ideias e funcionalidades; o oposto de um amontoado descoordenado (Brooks) | 5.2 |
| Classe; privado; cliente; interface | Mecanismos de ocultamento | 5.3 |
| Desenvolvimento em paralelo; flexibilidade a mudanças; facilidade de entendimento | Três benefícios do ocultamento (Parnas) | 5.3 |
| Separação de interesses; interesse | Cada classe implementa um único interesse (funcionalidade, requisito ou responsabilidade); equivale a ser coesa | 5.4 |
| Acoplamento aceitável / ruim | Via interface pública estável / não mediado por interface estável (arquivo/BD, global, interface instável) | 5.5 |
| Acoplamento estrutural / evolutivo (lógico) | Referência explícita no código / mudanças em B se propagam para A | 5.5 |
| Episódio do left-pad | Biblioteca de 11 linhas removida do npm deixou fora do ar, por horas, sistemas que dependiam dela indiretamente (2016) | 5.5 |
| Princípios SOLID (S, O, L, I, D) | SRP, Aberto/Fechado, Liskov, ISP, DIP | 5.6 |
| Apresentação × regras de negócio | Separação típica do SRP | 5.6.1 |
| Prefira Interfaces a Classes | Forma prática do DIP | 5.6.3 |
| Herança de classes / de interfaces; composição; reúso caixa-branca / caixa-preta | `class A extends B` (reúso de código) / `interface I extends J`; composição > herança | 5.6.4 |
| Princípio do Menor Conhecimento | Demeter: fale só com os "amigos", não com os "amigos dos amigos" | 5.6.5 |
| Linhas de código; LCOM; CBO; Complexidade Ciclomática | Métricas de tamanho, coesão, acoplamento e complexidade | 5.7 |
| Classitis | Excesso de classes pequenas (Ousterhout) | Ex. 3 |

## Citações para guardar

- Ousterhout: "the most fundamental problem in computer science is problem decomposition" (epígrafe).
- Brooks: "Integridade conceitual é a consideração mais importante no projeto de sistemas." (5.2)
- Parnas: "A efetividade de uma determinada modularização depende do critério usado para dividir um sistema em módulos." (5.3)
- Gamma et al.: "Herança expõe para subclasses detalhes de implementação das classes pai. Logo, frequentemente diz-se que herança viola o encapsulamento das classes pai." (5.6.4)
- Kent Beck: "Dois elementos estão acoplados quando mudanças em um elemento demandam mudanças em um outro elemento." (5.5)
- Ken Thompson (via Eric Raymond): "Um dos dias mais produtivos da minha vida foi quando eu deletei 1.000 linhas de código de um sistema." (5.7)

## Exercícios de fixação

| Q | Seção | Resposta resumida |
|---|-------|-------------------|
| 1 | 5.3 | (1) **Desenvolvimento em paralelo**: classes que ocultam suas informações podem ser implementadas ao mesmo tempo por desenvolvedores diferentes → menor tempo total; (2) **Flexibilidade a mudanças**: trocar a implementação de uma classe (ex.: Ci lenta → Ci') sem afetar o resto, com menor risco de bugs em outras classes; (3) **Facilidade de entendimento**: um novo desenvolvedor só precisa entender as classes pelas quais é responsável. |
| 2 | 5.3 (Aviso: unidades maiores), 5.4, 5.5 | **Melhora o acoplamento** (entre arquivos/módulos): A e B mudam juntas (acoplamento evolutivo: "mudanças em B tendem a se propagar para A"); na mesma unidade, as mudanças ficam confinadas a um só arquivo. **Piora a coesão**: o arquivo passa a reunir classes com responsabilidades diferentes (mais de "um único motivo para modificar"); repetida, a estratégia gera arquivos grandes e heterogêneos. Ressalva: a dependência lógica entre as classes A e B continua; o ideal seria rever responsabilidades ou estabilizar a interface entre elas. |
| 3 | 5.4, 5.5 (exercício 3) | Com classitis cada classe é pequena e coesa, mas cada funcionalidade depende da colaboração de muitas classes: o acoplamento total cresce (muitas dependências, inclusive indiretas) e a responsabilidade de uma funcionalidade fica espalhada, perdendo-se a coesão no nível do sistema/módulo. "Minimize o acoplamento" não é "elimine": dividir demais troca uma classe grande pouco coesa por muitas classes fortemente acopladas, e entender interfaces e relações custa mais do que a simplicidade individual. |
| 4 | 5.5 | (a) **Aceitável**: A usa só métodos públicos de B, e a interface de B é estável sintática e semanticamente → mudanças em B raramente afetam A. (b) **Ruim**: mudanças em B podem facilmente impactar A, porque a dependência não é mediada por interface estável (A acessa arquivo/BD de B; global compartilhada; interface de B instável, ex.: métodos renomeados com frequência). (c) **Estrutural**: A tem referência explícita a B no código (ex.: `Estacionamento`→`Hashtable`); pode ser aceitável ou ruim. (d) **Evolutivo/lógico**: mudanças em B tendem a se propagar para A, mesmo sem referência explícita (ex.: A lê inteiro de arquivo gravado por B); é ruim. |
| 5 | 5.3.1, 5.5.1 | (1) **Estrutural e aceitável**: `Estacionamento` tem atributo `Hashtable` e só usa métodos públicos de uma interface estável da biblioteca Java. (2) **Estrutural e ruim**: na v1 de `Estacionamento`, a `public Hashtable veiculos` é manipulada direto pelos clientes (`e.veiculos.put(...)`), e trocar a estrutura de dados quebra todos eles; ou A chama métodos públicos de B, mas B os renomeia com frequência (interface instável). |
| 6 | 5.5, 5.5.1 (Ex. 2) | Sim: acoplamento evolutivo (lógico). Ex. do texto: `B.g()` grava um inteiro em `arq1.db` e `A.f()` o lê; A não declara nada do tipo B (sem acoplamento estrutural), mas mudar o formato do arquivo em B quebra A. É ruim, pois não é mediado por interface: o desenvolvedor de B pode nem saber que A lê o arquivo. |
| 7 | 5.4, 5.5 | Coesão. Acoplamento é "a força da conexão entre duas classes", e com tudo em `main` não há unidades distintas a acoplar. Coesão exige que cada unidade implemente um único serviço, com "um único motivo para modificar"; um `main` com o programa inteiro mistura todas as responsabilidades (entrada, regras, saída...), o extremo da baixa coesão (como `sin_or_cos`, só que no programa inteiro). |
| 8 | 5.6.1 | **Responsabilidade Única**: o handler de interface (`onclick`) mistura apresentação (ler text fields) com regras de negócio e transação de BD (retirar/depositar). |
| 9 | 5.6.4 | Eliminar **herança (de classes)**: encapsulamento e polimorfismo (via interfaces) bastam; herança quebra ocultamento (caixa-branca) e pode ser substituída por composição, como fazem Go e Rust. |
| 10 | 5.6.5 | **Demeter**: `conta.getCliente().getMailAddress()` fala com "estranho" (Cliente obtido por retorno). Alterar para `conta.getMailAddressCliente()` ou receber `Cliente` como parâmetro: `sendMail(Cliente cliente, String msg)`. |
| 11 | 5.6.5 | **Demeter**: `func.getDataContratacao().format()` chama método de objeto retornado. Solução: `func.getDataContratacaoFormatada()` (Funcionario faz a formatação). |
| 12 | 5.6.7 | **Liskov**: B fortalece a pré-condição (x > 10 em vez de x > 0) e enfraquece a pós-condição (exp > −50 em vez de > 0); clientes de A que passam x = 5 ou esperam resultado positivo quebram com B. |
| 13 | 5.7 (CBO, LCOM) | CBO = 5 (B por herança; C por atributos; D, E, F por parâmetros). **LCOM = 1**: dos 3 pares, (m1,m2) compartilham f2 e (m2,m3) compartilham f3; só (m1,m3) não compartilha atributo. |
| 14 | 5.7 (LCOM) | A: f, g, h todos usam `x` → nenhum par com interseção vazia → LCOM = 0. B: f usa x, g usa y, h usa z → os 3 pares têm interseção vazia → LCOM = 3. A é mais coesa. |
| 15 | 5.7.2 | Por convenção, métricas de software são interpretadas como "quanto maior, pior". Coesão é exceção (quanto maior, melhor); para manter a convenção, LCOM foi planejada para medir a falta de coesão: conta pares de métodos sem atributos em comum, e quanto maior, pior o projeto. |
| 16 | 5.7.2 | Não. Excluem-se construtores e getters/setters: construtores tendem a ter atributos em comum com a maioria dos métodos (a classe pareceria mais coesa) e getters/setters tendem ao contrário, pois cada um acessa um só atributo (aumentariam artificialmente os pares disjuntos). |
| 17 | 5.7.4 | Sim. A CC é definida sobre o grafo de fluxo de controle (nodos = comandos, arestas = fluxos), conceito da Teoria dos Grafos (número ciclomático); a forma simplificada usa "comandos de decisão + 1" (`if`, `while`, `case`, `for`...), noção comum às linguagens. Ressalva: a contagem prática exige mapear quais construções de cada linguagem são decisões. |
| 18 | 5.7 | Método sem desvios, ex. `int soma(int a, int b) { return a + b; }` → CC = 1. |
| 19 | 5.3, 5.4, 5.5; Lopes | A versão monolítica (`04-monolith/tf-04.py`) é um único fluxo sem funções nem classes, com estado global (`word_freqs`, `stop_words`) e laços aninhados que fazem leitura, separação de palavras, filtragem, contagem, ordenação e impressão. A versão OO (`11-things/tf-11.py`) decompõe em `DataStorageManager` (lê e normaliza o texto; `words()`), `StopWordManager` (`is_stop_word`), `WordFrequencyManager` (`increment_count`, `sorted`) e `WordFrequencyController` (`run`). Vantagens da OO num sistema maior: ocultamento (cada classe esconde sua estrutura de dados), o que permite desenvolvimento em paralelo e troca de implementação; coesão (uma responsabilidade por classe); acoplamento aceitável por interfaces pequenas, em vez de globais (acoplamento ruim). |

## Referências

- LOPES, Cristina. *Exercises in Programming Style* (programas `04-monolith/tf-04.py` e `11-things/tf-11.py`).
