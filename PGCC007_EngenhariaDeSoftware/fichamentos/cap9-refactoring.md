# Fichamento - Cap. 9: Refactoring

- **Obra:** VALENTE, Marco Tulio. *Engenharia de Software Moderna: Princípios e Práticas para Desenvolvimento de Software com Produtividade*. 2020. Cap. 9 (versão HTML, engsoftmoderna.info).
- **Epígrafe:** "I'm not a great programmer; I'm just a good programmer with great habits." - Kent Beck.
- **Estrutura:** 9.1 Introdução · 9.2 Catálogo de Refactorings · 9.3 Prática de Refactoring · 9.4 Refactorings Automatizados · 9.5 Code Smells.

## Ideia central

**Refactorings** são **transformações de código que melhoram a manutenibilidade de um sistema, mas sem afetar o seu funcionamento**, ou seja, **preservam o comportamento (a semântica)**. Eles são a resposta à **2ª Lei de Lehman**: à medida que um sistema sofre manutenções, sua complexidade cresce e sua estrutura se deteriora, *a não ser que um trabalho seja feito para estabilizar ou evitar esse declínio*; modernamente, esse trabalho se chama refactoring. O capítulo apresenta um **catálogo** (na linha de Fowler: nome, motivação, mecânica e exemplos), com destaque para **Extração de Método** (o "canivete suíço"), Inline, **Movimentação de Método** (Pull Up / Push Down), **Extração de Classe** / de Interface e **Renomeação**, além de refactorings locais. Discute a **prática**: **testes de unidade** como pré-requisito (rede de segurança) e refactorings **oportunistas** (a maioria) × **planejados** (raros); os **refactorings automatizados** de IDEs, cuja parte difícil é verificar **pré-condições**; e fecha com **code smells**, que são *indicadores* (não ordens) de código que talvez deva ser refatorado, e com a metáfora da **dívida técnica** (Cunningham, 1992).

## Resumo por seção

### 9.1 Introdução

- Software precisa de manutenção, assim como precisa ser testado (cap. 8). Tipos (da Introdução do livro): **corretiva** (bug), **evolutiva** (nova funcionalidade pedida por usuários ou dono do produto) e **adaptativa** (mudou regra de negócio ou tecnologia). Refactoring é um quarto cuidado: a **manutenibilidade** em si.
- **Leis de Lehman** (Meir Lehman, IBM, início dos anos 70; também "Leis da Evolução de Software"), sobre envelhecimento, qualidade interna e evolução:
  1. Um sistema deve ser **continuamente mantido** para se adaptar ao seu ambiente, até o ponto em que se torna mais vantajoso **substituí-lo** por um sistema novo. Justifica manutenções adaptativas e evolutivas e admite que sistemas "morrem".
  2. À medida que um sistema sofre manutenções, sua **complexidade interna aumenta** e a **qualidade de sua estrutura deteriora-se**, *a não ser que um trabalho seja realizado para estabilizar ou evitar tal fenômeno*. Esse trabalho é o refactoring.
- **Definição em três partes:**
  1. **Transformações de código**: dividir uma função em duas, renomear uma variável, mover uma função para outra classe, extrair uma interface etc.
  2. **Objetivo**: melhorar a **manutenibilidade**: modularidade, projeto/arquitetura, testabilidade, legibilidade; código mais fácil de entender e modificar.
  3. **Restrição**: não adianta melhorar a manutenibilidade e prejudicar o funcionamento: o sistema deve funcionar **exatamente como antes**. Refactorings devem **preservar o comportamento ou a semântica** do sistema.
- **O que "preservar comportamento" significa:** para as mesmas entradas, o programa produz as mesmas saídas e os mesmos efeitos observáveis (valores retornados, dados gravados, mensagens exibidas, exceções lançadas). Não basta compilar: no exemplo da Seç. 9.4.1, mover uma classe de pacote faz uma chamada passar a executar **outro método**, e por isso aquilo **não é um refactoring**. **Restrição prática:** durante um refactoring não se acrescenta funcionalidade nem se corrige bug (isso muda o comportamento); essas mudanças vêm em passos separados, antes ou depois. Se o comportamento observável mudou, não foi refactoring. Daí a dependência de uma boa suíte de testes, que deve continuar passando sem alteração.
- **Histórico:** o termo não existia nas décadas de 70 e 80. Um dos primeiros usos foi na tese de doutorado de **William Opdyke** (Universidade de Illinois, **1992**). Em **1999**, refactoring entrou nas práticas de **Extreme Programming** (remover duplicação, melhorar a comunicação, simplificar ou flexibilizar o código). Em **2000**, **Martin Fowler** lançou o livro *Refactoring* com um **catálogo** de dezenas de refactorings, cada um com nome (um **vocabulário**, como os padrões do cap. 6), mecânica e exemplos. 2ª edição: 2018.
- A epígrafe de Kent Beck (citada por Fowler) ressalta os **bons hábitos**: além de manutenções corretivas, adaptativas e evolutivas, cuidar da manutenibilidade com **refactorings frequentes**.
- **Tradução:** o substantivo *refactoring* não é traduzido (já faz parte do vocabulário dos desenvolvedores brasileiros); o verbo *to refactor* vira **refatorar**.
- **Aviso:** é comum usar "refatorar" para melhorar **outros requisitos não-funcionais** (desempenho, concorrência, usabilidade). O livro usa o termo **restrito à definição original**: só modificações que melhoram a **manutenibilidade**.

**Atributos de qualidade impactados por refactoring:**

| Atributo | Efeito esperado |
|----------|-----------------|
| Manutenibilidade | Objetivo da definição: o sistema fica mais fácil e barato de modificar |
| Legibilidade / compreensibilidade | Nomes melhores, métodos menores, menos comentários explicando código ruim |
| Modularidade (coesão e acoplamento) | Métodos nas classes certas (Movimentação), classes coesas (Extração de Classe), menos globais |
| Testabilidade | Métodos extraídos podem ser testados isoladamente (motivação com 6 ocorrências no estudo de 9.2.2) |
| Reúso | Principal motivação de Extração de Método (43 ocorrências); fim da duplicação |
| Extensibilidade / flexibilidade | Interfaces extraídas, polimorfismo no lugar de `switch`, novas funcionalidades mais fáceis (Kent Beck: "torne a mudança fácil") |
| Funcionalidade / correção | **Não deve mudar**: é a restrição da definição (preservação do comportamento) |
| Desempenho, usabilidade, concorrência | **Não são objetivo** de refactoring no sentido do livro (Aviso de 9.1) |

### 9.2 Catálogo de Refactorings

- Apresenta os principais refactorings do catálogo de Fowler com **nome, motivação, mecânica e exemplos**, vários deles reais, retirados de sistemas de código aberto no GitHub (IntelliJ, um app Android, JHotDraw).

#### 9.2.1 Extração de Método (*Extract Method*)

- **Mecânica:** extrair um trecho de código de um método `f` para um novo método `g`; `f` passa a chamar `g`. Antes: `f` = A; B; C. Depois: `g` = B e `f` = A; `g()`; C.
- **Variações:** extrair vários métodos `g1, ..., gn` de um mesmo `f`, ou extrair o **mesmo** `g` de vários `f1, ..., fn` para **eliminar duplicação**.
- **Parâmetros e retorno:** variáveis locais de `f` usadas pelo trecho viram **parâmetros** de `g`; variáveis modificadas em `g` e usadas depois em `f` devem ser **retornadas**; variáveis locais usadas **só** no trecho extraído têm a **declaração** movida para `g`.
- É o **"canivete suíço" dos refactorings**, pelo número de aplicações; a principal é quebrar um método grande em métodos menores, cada um com função específica revelada pelo nome. O método original vira uma sequência de chamadas.
- **Exemplo real (Android):** um `onCreate(SQLiteDatabase database)` com mais de **200 linhas** de comandos SQL criando tabelas passou por **sete Extrações de Método** (`createCellSignalTable(database)`, `createSilentSmsTable(database)`, `createLocationTable(database)` etc.); o método caiu para **sete linhas**, e cada método extraído recebe o banco como parâmetro.
- Exemplo em Java. Antes:

```java
void imprimirFatura(Fatura fatura) {
    double total = 0;
    for (Item item : fatura.getItens()) {
        total += item.getPreco() * item.getQuantidade();
    }
    System.out.println("Cliente: " + fatura.getCliente());
    System.out.println("Total: " + total);
}
```

- Depois da extração de `calcularTotal` (a variável `total`, usada depois da extração, vira valor de retorno; `fatura` vira parâmetro):

```java
void imprimirFatura(Fatura fatura) {
    double total = calcularTotal(fatura);
    System.out.println("Cliente: " + fatura.getCliente());
    System.out.println("Total: " + total);
}

double calcularTotal(Fatura fatura) {
    double total = 0;
    for (Item item : fatura.getItens()) {
        total += item.getPreco() * item.getQuantidade();
    }
    return total;
}
```

#### 9.2.2 Motivações para Extração de Métodos

- Estudo de 2016 (Danilo Silva, Nikolaos Tsantalis, da Concordia, e o autor; *Why We Refactor?*) com desenvolvedores do GitHub revelou **11 motivações** para Extração de Método:

| Motivação | Ocorrências |
|-----------|-------------|
| Extrair método para **reúso** em outras partes do código | 43 |
| Introduzir **assinatura alternativa** para um método existente | 25 |
| **Dividir** um método em partes menores para melhorar o entendimento | 21 |
| Remover **duplicação** de código | 15 |
| Facilitar a implementação de nova funcionalidade ou correção de bug | 14 |
| Método com **nome melhor** ou menos parâmetros; o original é depreciado e delega | 6 |
| Permitir o **teste** do método extraído (testabilidade) | 6 |
| Permitir que **subclasses sobrescrevam** o método extraído | 4 |
| Permitir um método **recursivo** | 2 |
| Introduzir um **método fábrica** (chamadas de `new` movidas para o novo método) | 1 |
| Implementar operações **assíncronas** (método executado em thread independente) | 1 |

- A principal motivação é o **reúso**: o código necessário já existia dentro de `f`, então é extraído para `g` e chamado onde se precisa.
- **Assinatura alternativa:** `log(String msg)` vira `log(String msg, boolean console)` (com um `if (console) System.out.println(msg)`), e `log(String msg)` passa a chamar `log(msg, false)`. Tecnicamente é uma Extração de Método: todo o código foi extraído para um novo método, e **pequenos ajustes** no código extraído (o `if`) não descaracterizam a transformação.

#### 9.2.3 Inline de Método (*Inline Method*)

- **Sentido contrário** à extração: um método pequeno (uma ou duas linhas), chamado poucas vezes, traz pouco benefício de reúso e legibilidade; remove-se o método e incorpora-se seu corpo nos pontos de chamada.
- É uma operação **mais rara e menos importante** do que a Extração.
- **Exemplo real (IntelliJ):** `writeContentToFile(revision)` tinha uma linha (`getVirtualFile().setBinaryContent(revision)`) e uma única chamada, em `write`; após o inline, `write` passou a fazer `virtualFile.setBinaryContent(revision)` diretamente.

#### 9.2.4 Movimentação de Método (*Move Method*)

- Um método `f` implementado na classe `A` pode usar mais serviços (ter mais dependências) de uma classe `B`; avalia-se movê-lo para `B`. Benefícios: melhora a **coesão** de `A`, diminui o **acoplamento** entre `A` e `B` e torna ambas mais fáceis de entender e modificar.
- É um dos refactorings com **maior potencial para melhorar a modularização**: como não se restringe a uma classe, pode ter impacto positivo na **arquitetura**, garantindo métodos nas classes apropriadas do ponto de vista funcional e arquitetural.
- **Exemplo real (IntelliJ):** `averageAmongMedians(long[] time, int part)`, que calcula a média das medianas de parte de um vetor, estava em `PlatformTestUtil` (utilitários para execução de testes de unidade) sem usar nenhum método ou atributo da classe. Foi movido para `ArrayUtil` (utilitários de vetores). Como é **estático**, bastou trocar o nome da classe nos pontos de chamada.
- Quando os clientes não têm referência para objetos da nova classe, deixa-se em `A` uma implementação que **apenas delega** para `B` (`void f() { b.f(); }`), e nenhum cliente precisa mudar.
- Na **mesma hierarquia** de classes: **Pull Up Method** (move um método de subclasses para a superclasse; ex.: `f` duplicado em `B1` e `B2` sobe para `A`, evitando duplicação) e **Push Down Method** (move da superclasse para a subclasse; ex.: `f` em `A` só interessa a `B1`, então desce para `B1`).
- Refactorings podem ser feitos **em sequência**: em `A.f()` (`S1; S2;`), extrai-se `g()` com `S2` e move-se `g` para `B`; `f` fica `S1; b.g();`.

#### 9.2.5 Extração de Classes (*Extract Class*)

- Recomendada quando uma classe `A` tem **muitas responsabilidades e atributos**, alguns relacionados entre si e que "poderiam ter vida própria"; extraem-se para uma nova classe `B`, e `A` passa a ter um atributo do tipo `B`.
- **Exemplo:** `Pessoa` com `codigoArea`, `fone`, `codigoAreaCelular`, `celular` → nova classe `Fone` (`codigoArea`, `numero`); `Pessoa` passa a ter `Fone foneFixo` e `Fone foneCelular`.
- **Extração de Interfaces** (*Extract Interface*), refactoring similar: de `LinkedList` e `ArrayList` extrai-se a interface `List` com os métodos comuns, e os clientes passam a praticar **Prefira Interfaces a Classes Concretas** (cap. 5).

#### 9.2.6 Renomeação (*Rename*)

- Phil Karlton: só há duas coisas difíceis em Ciência da Computação, **invalidação de cache e dar nomes às coisas**. Renomeia-se variável, função, método, parâmetro, atributo, classe etc. porque o nome não foi bem escolhido ou porque a responsabilidade do elemento mudou e o nome ficou desatualizado. É um dos refactorings **mais populares**.
- A parte complexa não é renomear, mas **atualizar as referências**. Se `f` for muito usado, cria-se `g` com o código de `f` (o novo nome) e mantém-se `f` **depreciado** (`@Deprecated`), apenas delegando para `g`.
- **Depreciação:** mecanismo da linguagem que indica que um elemento está desatualizado e desencoraja seu uso; o compilador emite um *warning*. Torna a renomeação mais **segura**, pois não obriga a atualizar de uma vez todas as chamadas (que podem estar espalhadas em diversos programas) e dá tempo para os clientes se adaptarem.
- Refactorings, mesmo os simples, devem ser feitos em **pequenos passos** (*baby steps*), para garantir que não prejudiquem o funcionamento do sistema.

#### 9.2.7 Outros Refactorings

- Os anteriores têm **escopo global** (maior potencial para melhorar o **projeto**); os seguintes têm **escopo local**, melhorando a implementação interna de um método:
  - **Extração de Variáveis**: simplificar expressões; `x1 = (-b + sqrt(b*b-4*a*c)) / (2*a);` vira `delta = b*b-4*a*c;` e `x1 = (-b + sqrt(delta)) / (2*a);`.
  - **Remoção de Flags**: trocar variáveis de controle (*flags*) por `break` ou `return`; um `search` com `while ((i < a.length) && (!achou))` vira um `for` que faz `return true` ao encontrar e `return false` no fim.
  - **Substituição de Condicional por Polimorfismo**: um `switch (aluno.type)` que atribui a bolsa (graduação 500, mestrado 1500, doutorado 2500) vira `bolsa = aluno.getBolsa();`; o atributo `type` some, `getBolsa()` é **abstrato** em `Aluno` e implementado em `AlunoGraduacao`, `AlunoMestrado`, `AlunoDoutorado`.
  - **Remoção de Código Morto**: deletar métodos sem chamadas, classes não instanciadas nem herdadas, atributos não usados. Parece raro, mas em sistemas grandes, desenvolvidos ao longo de anos por programadores diferentes, há quantidade considerável de código não mais chamado.

### 9.3 Prática de Refactoring

- **Testes são pré-requisito:** a realização bem-sucedida de refactorings depende de **bons testes, principalmente de unidade**. Sem eles, é arriscado mudar um sistema, ainda mais quando a mudança não agrega funcionalidade nem corrige bugs. Os testes são a **rede de segurança** que mostra que o comportamento foi preservado: devem passar antes e continuar passando depois de cada passo.
- **Ousterhout:** testes facilitam refactorings; sem uma suíte, mudanças estruturais ficam arriscadas, os bugs tendem a ficar escondidos até a produção (onde custam mais); desenvolvedores passam a **evitar refatorar** e se limitam ao necessário para funcionalidades e bugs, então "a complexidade vai se acumulando e erros de projeto não são corrigidos".
- Cap. 8: no TDD (**Red-Green-Refactor**), refatora-se com os testes verdes como garantia.
- **Quando refatorar:** dois modos.
  - **Oportunistas:** no meio de outra tarefa (corrigir bug, implementar funcionalidade), ao perceber nome pouco claro, método grande, condicional complexo, código não usado etc.; deve-se **refatorar imediatamente**. Numa hora de trabalho numa funcionalidade, é compreensível e desejável investir **20% ou mais** em refactorings. Kent Beck: "Para cada mudança que você tiver que realizar em um sistema, primeiro torne essa mudança fácil (aviso: isso pode ser difícil), então realize a mudança facilmente." A dificuldade de implementar uma mudança pode vir de o código não estar preparado para ela: um passo atrás (refatorar) para dar dois à frente. Fora do livro, essa postura costuma ser associada à "regra do escoteiro" (deixar o código mais limpo do que o encontrou).
  - **Planejados:** mudanças mais **profundas, demoradas e complexas**, que não cabem no meio de outra tarefa e são feitas em **sessões dedicadas**. Ex.: quebrar um pacote em subpacotes (exige atualizações em várias partes); ou o time **negligenciou** refactorings por muito tempo e acumulou muitos pendentes.
- **Qual deve predominar:** na maior parte das vezes, os refactorings são **oportunistas**; segundo Fowler, episódios planejados devem ser **raros**, e a maior parte do esforço deve ser "do tipo normal e oportunista".

### 9.4 Refactorings Automatizados

- IDEs automatizam refactorings: o usuário **seleciona** o trecho e a **operação**; a IDE a executa. Exemplo com figuras: marcar o nome do método `m1`, escolher *Refactor* → *Rename*, informar o novo nome (`m11`) e pedir para atualizar as referências; a IDE renomeia o método em `A` e atualiza as chamadas em `m3` e `m4`.
- O usuário ainda indica o trecho, o refactoring e os dados necessários (ex.: o novo nome); só a execução é automática.
- **Pré-condições:** antes de aplicar, a IDE verifica se a execução **não causará erro de compilação nem mudança de comportamento**. Ex.: renomear `m1` para `m2` é recusado se a classe já tem um método `m2`.

#### 9.4.1 Verificação de Pré-condições de Refactorings

- Verificar pré-condições **não é trivial**. Exemplo de **Friedrich Steimann e Andreas Thies**: `A` e `B` no mesmo pacote `P1`; `B` tem `public void m(Object o)` e `void m(String s)` (sem modificador = visível só no pacote); em `A`, `new B().m("abc")` executa `m(String)`.
- Movendo `B` para o pacote `P2` (**Movimentação de Classe**), o programa continua compilando, mas `m(String)` deixa de ser visível para `A`, e a chamada passa a executar **`m(Object)`**: o comportamento **muda**.
- Conclusão: essa Movimentação de Classe **não é um refactoring**, pois não preserva o comportamento. Uma IDE deveria detectar o problema e avisar que a operação não pode ser realizada. É o melhor exemplo de que preservar comportamento é mais do que "continuar compilando".

### 9.5 Code Smells

- **Code smells** (ou *bad smells*): **indicadores** de código de baixa qualidade (difícil de manter, entender, modificar ou testar), código que "não está cheirando bem" e **talvez** deva ser refatorado.
- "Indicadores" significa que **nem todo smell deve ser refatorado imediatamente**: depende da importância do trecho e da frequência com que será mantido.

#### 9.5.1 Código Duplicado

- **Principal smell**, com maior potencial de prejudicar a evolução: aumenta o esforço de manutenção (alterações replicadas, risco de **alterar uma cópia e esquecer outra**) e torna a base de código mais complexa (dados e comandos espalhados em vez de modularizados).
- Refactorings: **Extração de Método** (duplicação dentro de dois ou mais métodos), **Extração de Classe** (atributos e métodos repetidos em mais de uma classe), **Pull Up Method** (método presente em duas ou mais subclasses).
- **Clones** = trechos com código idêntico, segundo critérios que geram quatro tipos:
  - **Tipo 1:** mesmo código, diferenças apenas em **comentários e espaços**.
  - **Tipo 2:** clone do Tipo 1, mas as **variáveis podem ter nomes diferentes**.
  - **Tipo 3:** clone do Tipo 2, com **pequenas mudanças em comandos** (inserir, remover, alterar).
  - **Tipo 4:** **semanticamente equivalentes**, mas com **algoritmos diferentes**.
- Exemplo com `fatorial` iterativo: Tipo 1 insere comentário e tira espaços; Tipo 2 renomeia `fat`→`f` e `i`→`j`; Tipo 3 acrescenta `System.out.println(fat)`; Tipo 4 é a versão **recursiva**. Em todos os casos, bastaria uma função no sistema.
- **Mundo Real:** Yamashita e Moonen (Noruega, 2013), com 85 desenvolvedores: o smell que mais preocupa é **Código Duplicado** (quase 20 pontos), seguido de **Métodos Longos** (metade dos pontos).

#### 9.5.2 Métodos Longos

- Métodos devem ser pequenos, com nomes autoexplicativos. Métodos longos dificultam entender e manter; solução: **Extração de Método**. Não há limite universal de linhas (depende da linguagem, da relevância do método, do domínio), mas a tendência moderna é escrever métodos com **menos de 20 linhas**, por exemplo.

#### 9.5.3 Classes Grandes

- Classes com muitas responsabilidades e serviços não coesos; muitos atributos com **baixa coesão** entre eles; difíceis de entender, manter e **reusar** em outro pacote ou sistema. Solução: **Extração de Classe** (extrair `A'` de `A`, e `A` passa a ter um atributo do tipo `A'`).
- **Aprofundamento:** uma classe que monopoliza grande parte da "inteligência" do sistema é uma **God Class** (ou **Blob**); nomes genéricos como `Manager`, `System` ou `Subsystem` podem denunciá-la.

#### 9.5.4 Feature Envy

- Método que parece "invejar" dados e métodos de outra classe: acessa mais atributos e métodos de `B` do que de sua classe `A`. Solução: **Movimentação de Método** para a classe invejada.
- **Exemplo (JHotDraw):** `fireAreaInvalidated2(AbstractTool abt, Double r)` em `DrawingEditorProxy` faz três chamadas, todas sobre `abt` (`abt.getView().drawingToView(...)`, `abt.fireAreaInvalidated(r)`), e não usa nada de sua própria classe → candidato a ir para `AbstractTool`.

#### 9.5.5 Métodos com Muitos Parâmetros

- Duas soluções principais: (1) se um parâmetro pode ser **obtido pelo próprio método chamado**, removê-lo (`p2 = p1.f(); g(p1, p2);` vira `g(p1)`, que faz `p2 = p1.f()` internamente; no catálogo de Fowler, *Replace Parameter with Query*); (2) **criar um tipo que agrupe parâmetros**: `f(Date inicio, Date fim)` vira `f(DateRange range)` (no catálogo, *Introduce Parameter Object*).

#### 9.5.6 Variáveis Globais

- Geram **acoplamento ruim** (cap. 5) e impedem entender um módulo de forma independente. Em `return x + g;`, com `g` global, não dá para saber o que `f` retorna só lendo `f`: uma linha **distante e não relacionada** pode alterar `g` e introduzir bugs. Em Java, **atributos estáticos** funcionam como globais e também são smell. Remédio usual: encapsular o dado atrás de métodos de uma classe ou passá-lo como parâmetro.

#### 9.5.7 Obsessão por Tipos Primitivos

- Usar `int`, `float`, `String` etc. no lugar de classes. Ex.: CEP como `String` em vez de uma classe `CEP`. Uma classe oferece **métodos** para manipular o valor; a construtora pode **validar** o CEP, e essa responsabilidade sai dos clientes. Recomenda-se criar classes que encapsulem primitivos e, sempre que possível, que sejam **imutáveis** (próximo smell).

#### 9.5.8 Objetos Mutáveis

- Smell da **2ª edição** de Fowler. Objeto **imutável**, uma vez criado, não muda; para isso, atributos **`private` e `final`** e a classe **`final`** (sem subclasses); para "alterar", cria-se **nova instância**. Ex.: `String` em Java: `s1.toUpperCase()` não altera `s1`, retorna uma cópia (imprime `Hello World` e depois `HELLO WORLD`).
- **Vantagens:** podem ser **compartilhados livre e seguramente** com outras funções (quem recebe não altera o conteúdo); são **thread-safe por construção** (condições de corrida só ocorrem quando múltiplas threads alteram estado).
- **Contexto da linguagem:** em linguagens funcionais o smell nunca ocorre (tudo é imutável); em imperativas é normal ter objetos mutáveis: o objetivo é **minimizá-los**, tornando imutáveis objetos **pequenos e simples** (`CEP`, `Moeda`, `Endereco`, `Data`, `Hora`, `Fone`, `Cor`, `Email`). Exemplo: classe `Data` final, com `dia`, `mes`, `ano` `final private`, validados por `check` no construtor (lança `InvalidDateException`).

#### 9.5.9 Classes de Dados

- Classes **só com atributos** (no máximo getters e setters). Não são sempre erro de projeto; o importante é verificar a possibilidade de **mover para elas comportamento** que hoje está espalhado em outras classes.

#### 9.5.10 Comentários

- Kernighan e Plauger (*Elements of Programming Style*): "**Não comente código ruim, reescreva-o.**" Refatorado o código, o comentário tende a ficar desnecessário.
- Ex.: método `f` com blocos precedidos de comentários `task1`, `task2`, ..., `taskn` → extrair cada bloco para `task1()`, `task2()`, ..., `taskn()`; `f` vira uma sequência de chamadas cujos **nomes** dizem o que fazem.

**Tabela-resumo: code smell → refactoring indicado**

| Code smell | Sintoma | Refactoring indicado |
|------------|---------|----------------------|
| Código duplicado | Mesmo código (clones Tipo 1 a 4) em vários lugares | Extração de Método; Extração de Classe; Pull Up Method |
| Métodos longos | Método com muitas linhas e várias tarefas | Extração de Método (e Extração de Variáveis, Remoção de Flags dentro dele) |
| Classes grandes (God Class / Blob) | Muitos atributos e responsabilidades, baixa coesão | Extração de Classe (e Extração de Interface) |
| Feature envy | Método usa mais dados e métodos de outra classe que da sua | Movimentação de Método |
| Métodos com muitos parâmetros | Lista longa de parâmetros | Obter o parâmetro dentro do método (*Replace Parameter with Query*); agrupar em um tipo, ex. `DateRange` (*Introduce Parameter Object*) |
| Variáveis globais (e atributos estáticos) | Resultado depende de valor alterável em qualquer parte | Encapsular o dado em classe com métodos de acesso ou passá-lo como parâmetro |
| Obsessão por tipos primitivos | `String`/`int` no lugar de conceitos do domínio (CEP, Moeda) | Criar classe que encapsule o primitivo e valide o valor (*Replace Primitive with Object*) |
| Objetos mutáveis | Estado de objetos pequenos e simples pode ser alterado | Tornar a classe imutável: atributos `private final`, classe `final`, operações retornam nova instância |
| Classes de dados | Só atributos, getters e setters | Movimentação de Método: levar para a classe o comportamento espalhado |
| Comentários | Comentários explicando código ruim | Reescrever: Extração de Método e Renomeação com nomes que dispensem o comentário |
| Código morto | Métodos, classes ou atributos não usados | Remoção de Código Morto |
| Condicionais sobre tipo (`switch` por `type`) | Mesmo `switch` decide comportamento por categoria | Substituição de Condicional por Polimorfismo |

#### Dívida técnica (Aprofundamento)

- Termo de **Ward Cunningham (1992)** para os problemas técnicos que dificultam a manutenção e a evolução: **falta de testes**, problemas arquiteturais (sistemas parecidos com uma ***big ball of mud***), **muitos code smells**, ausência de documentação.
- Escolha de "dívida" para ser compreendido por **gerentes e leigos**: se não for resolvida, cobra **juros**, que aparecem como sistemas inflexíveis e difíceis de manter, onde corrigir bugs e implementar funcionalidades leva cada vez **mais tempo e mais risco**.
- **Exemplo numérico:** no módulo `M` com dívida, a funcionalidade F1 custa **3 dias**; sem a dívida, custaria **2**. O dia extra são os **juros**. Pagar o **principal** (remover a dívida de `M`) custa **4 dias**: para só F1 não compensa, mas se vierem F2, F3, F4... em `M`, pagar o principal compensa.
- Relação com o restante do capítulo: refactorings **oportunistas** evitam que os juros cresçam (amortização contínua, a cada tarefa); refactorings **planejados** pagam parcelas grandes do principal quando a dívida já se acumulou.

## Conceitos e termos em destaque

| Termo | Definição resumida | Seção |
|-------|--------------------|-------|
| Leis de Lehman (Leis da Evolução de Software) | 1ª: mudança contínua até a substituição; 2ª: complexidade cresce e estrutura se deteriora, salvo trabalho para evitar | 9.1 |
| Refactoring; refatorar | Transformação de código que melhora a manutenibilidade e preserva o comportamento (semântica) | 9.1 |
| Preservação de comportamento | Mesmas saídas e efeitos observáveis antes e depois; sem novas funcionalidades nem correções no mesmo passo | 9.1, 9.4.1 |
| Extração de Método | Trecho de `f` vira novo método `g`, chamado por `f`; "canivete suíço" | 9.2.1 |
| Movimentação de Método; delegação | Mover `f` para a classe que ele mais usa; deixar na origem método que só delega | 9.2.4 |
| Pull Up Method / Push Down Method | Movimentação para a superclasse / para uma subclasse | 9.2.4 |
| Extração de Classe / de Interface | Atributos relacionados viram nova classe (`Fone`) / interface comum (`List`) | 9.2.5 |
| Renomeação; depreciação (`@Deprecated`) | Nome melhor; manter o antigo depreciado, delegando, dá tempo aos clientes | 9.2.6 |
| Testes de unidade como rede de segurança | Pré-requisito para refatorar com segurança | 9.3 |
| Refactoring oportunista / planejado | No meio de outra tarefa (maioria) / em sessões dedicadas (raros) | 9.3 |
| "Torne a mudança fácil, então faça a mudança fácil" | Kent Beck: um passo atrás para dar dois à frente | 9.3 |
| Refactoring automatizado; pré-condições | IDE executa a operação após verificar que não quebra compilação nem comportamento | 9.4 |
| Movimentação de Classe (Steimann e Thies) | Mudar `B` de pacote faz `m("abc")` executar `m(Object)`: não é refactoring | 9.4.1 |
| Code smell (bad smell) | Indicador, não ordem, de código que talvez deva ser refatorado | 9.5 |
| Clones Tipo 1, 2, 3, 4 | Espaços/comentários; nomes de variáveis; pequenas mudanças em comandos; mesma semântica com outro algoritmo | 9.5.1 |
| God Class / Blob | Classe que monopoliza a inteligência do sistema | 9.5.3 |
| Dívida técnica; juros; principal | Problemas técnicos que cobram esforço extra a cada mudança; custo de removê-los | 9.5 (Aprofundamento) |

## Citações para guardar

- Kent Beck: "I'm not a great programmer; I'm just a good programmer with great habits." (epígrafe)
- 2ª Lei de Lehman: "À medida que um sistema sofre manutenções, sua complexidade interna aumenta e a qualidade de sua estrutura deteriora-se, a não ser que um trabalho seja realizado para estabilizar ou evitar tal fenômeno." (9.1)
- Definição: "Refactorings são transformações de código que melhoram a manutenibilidade de um sistema, mas sem afetar o seu funcionamento." (9.1)
- Phil Karlton: existem apenas duas coisas difíceis em Ciência da Computação: "invalidação de cache e dar nomes às coisas". (9.2.6)
- Ousterhout: "Sem uma suíte de testes, torna-se arriscado realizar mudanças estruturais em um sistema. [...] Consequentemente, a complexidade vai se acumulando e erros de projeto não são corrigidos." (9.3)
- Kent Beck: "Para cada mudança que você tiver que realizar em um sistema, primeiro torne essa mudança fácil (aviso: isso pode ser difícil), então realize a mudança facilmente." (9.3)
- Kernighan e Plauger: "Não comente código ruim, reescreva-o." (9.5.10)

## Exercícios de fixação

| Q | Seção | Resposta resumida |
|---|-------|-------------------|
| 1 | 9.1 (Aviso) | **(e) é a falsa.** Refactorings melhoram projeto (a), entendimento (b) e, por consequência, facilitam localizar e corrigir bugs (c) e implementar novas funcionalidades (d). Desempenho não é objetivo: pelo uso restrito do termo, refactoring só denota mudanças que melhoram a **manutenibilidade**; melhorar tempo de execução é outro requisito não-funcional. |
| 2 | 9.1, 9.3, 9.5 (dívida técnica) | Refactorings sistemáticos estão no sistema cuja curva de funcionalidades acumuladas **mantém a inclinação ao longo do tempo** (ou acelera), ainda que comece mais lenta; o outro começa mais rápido e depois **se achata**. Sem refactoring vale a 2ª Lei de Lehman e a dívida técnica cobra juros: cada funcionalidade custa mais e o ritmo cai; com refactoring, o custo por funcionalidade se mantém e, no longo prazo, entrega-se mais. |
| 3 | 9.3 | **Oportunistas**: feitos no meio de outra tarefa (bug, funcionalidade) assim que se percebe código mal implementado (nome ruim, método grande, condicional complexo, código morto); preparam a mudança ("torne a mudança fácil"). **Planejados**: mudanças profundas, demoradas e complexas (quebrar um pacote em subpacotes, atacar refactorings acumulados por negligência), feitas em sessões dedicadas. Os **oportunistas** devem ser mais comuns; os planejados devem ser raros (Fowler). |
| 4 | 9.2.1, 9.2.3 | **Extração de Método** e **Inline de Método** (o inline de `g` desfaz a extração). Outros pares: Pull Up Method e Push Down Method; renomear `f` para `g` e depois `g` para `f`. |
| 5 | 9.2.1 (parâmetros e retorno) | (a) `x` é lido no trecho → parâmetro: `void g(int x) { print x; }` e `f` fica `int x = 10; x++; g(x);`. (b) `x` é lido e alterado, mas não é usado depois → só parâmetro: `void g(int x) { x++; print x; }` e `f` fica `int x = 10; g(x);`. (c) `x` é alterado e **usado depois** (`int y = x+1`) → parâmetro e retorno: `int g(int x) { x++; print x; return x; }` e `f` fica `int x = 10; x = g(x); int y = x+1;`. (d) `y` é declarado no trecho, mas usado depois (`int z = y+1`) → declaração vai para `g`, que retorna `y`: `int g() { int y; y = h()*2; print y; return y; }` e `f` fica `int x = 10; int y = g(); int z = y+1;`. |
| 6 | 9.5.1 | **Tipo 1**: mesmo código, só com comentário acrescentado (ex.: após o `return`) e/ou espaços alterados (`if (n==1)`, quebras de linha). **Tipo 2**: como o Tipo 1, mas renomeando a variável/parâmetro `n` para, ex., `k` em todas as ocorrências. **Tipo 3**: como o Tipo 2, com pequena mudança em comandos, ex. inserir um `print` do resultado ou trocar o segundo `if` por `else if`. **Tipo 4**: mesma semântica com outro algoritmo, ex. versão **iterativa** com laço e duas variáveis para os dois termos anteriores (sem recursão). |
| 7 | 9.5.8 | (a) São mutáveis porque `add` altera o atributo `valor` do próprio objeto (`this.valor = this.valor + m.getValor()`); o estado muda após a criação. (b) `final class Moeda { private final double valor; Moeda(double valor) { this.valor = valor; } double getValor() { return valor; } Moeda add(Moeda m) { return new Moeda(this.valor + m.getValor()); } }`: atributo `private final`, classe `final`, e `add` retorna **nova instância** em vez de alterar `this`. |
| 8 | 9.5.10, 9.2.6 | Os comentários só repetem o que os **nomes** já dizem (`class Aluno`, `matricula`, `dataNascimento`, `endereco`, construtor `Aluno()`), sem acrescentar informação; viram ruído e custo de manutenção (podem ficar desatualizados). Com bons nomes, o código já é autoexplicativo. |
| 9 | 9.4 | Vantagens do refactoring via IDE: mais **rápido**; atualiza **todas** as referências (ex.: chamadas em `m3` e `m4`) sem esquecimentos; verifica **pré-condições** e recusa operações que causariam erro de compilação (ex.: já existe `m2`) ou mudança de comportamento; reduz erros manuais e, com isso, o receio de refatorar. |
| 10 | 9.4.1 | Uma IDE correta deve **detectar o conflito**: em `P2`, `m(String)` (visível só no pacote) deixa de ser acessível a `A`, e `new B().m("abc")` passaria a executar `m(Object)`; a operação muda o comportamento e não deveria ser aplicada sem ajuste (ex.: tornar `m(String)` público). Se a IDE só mover a classe, o código compila, mas a transformação **não é refactoring** (o ponto de Steimann e Thies). O resultado varia com a IDE e a versão. |

## Referências

- FOWLER, Martin. *Refactoring: Improving the Design of Existing Code*. Addison-Wesley, 1. ed., 2000.
- FOWLER, Martin. *Refactoring: Improving the Design of Existing Code*. Addison-Wesley, 2. ed., 2018.
- SILVA, Danilo; TSANTALIS, Nikolaos; VALENTE, Marco Tulio. Why We Refactor? Confessions of GitHub Contributors. *Foundations of Software Engineering (FSE)*, 2016.
- OPDYKE, William. *Refactoring Object-Oriented Frameworks*. Tese de doutorado, Universidade de Illinois, 1992.
- KERNIGHAN, Brian; PLAUGER, P. J. *The Elements of Programming Style*.
- OUSTERHOUT, John. *A Philosophy of Software Design*.

## Apêndice: Controle de versões (cap. 10)

- **VCS (Sistema de Controle de Versões)** oferece dois serviços: um **repositório** com a versão mais recente do código (e de documentação, configuração, manuais etc.) e a **recuperação de versões antigas** de qualquer arquivo (um "*undo* no tempo"). Hoje é inconcebível desenvolver sem VCS; ele permite a colaboração do time e diz aos operadores qual versão vai para produção.
- **Centralizados** (SCCS, início dos anos 70; **CVS**, meados dos 80; **Subversion/svn**, início dos 2000): arquitetura **cliente/servidor**, com **um único servidor** que guarda o repositório. O cliente obtém a versão mais recente, modifica e faz **commit direto no servidor**, o que torna a mudança visível para todos.
- **Distribuídos (DVCS)** (BitKeeper, 2000; **Mercurial** e **git**, 2005): arquitetura **peer-to-peer**; cada desenvolvedor tem na máquina um **servidor completo** com o repositório. Em teoria os peers são equivalentes; na prática há um **repositório central** com a versão de referência. Commits vão para o repositório **local**; a sincronização com o central é feita por **pull** (traz commits do central para o local) e **push** (envia commits locais para o central).
- **Vantagens do DVCS** sobre o centralizado:
  1. Trabalhar e versionar **offline**, pois o commit é local.
  2. **Commits mais frequentes**, inclusive de implementações parciais, já que não chegam imediatamente ao central.
  3. Commits **mais rápidos e leves** (operação local).
  4. Sincronização **não precisa ser com o central**: dois nós podem sincronizar entre si; é possível uma **hierarquia** de repositórios em que os commits nascem nas folhas e sobem até o central.
- **Git:** DVCS liderado por **Linus Torvalds**, criado em 2005 quando a empresa do BitKeeper (usado no kernel do Linux) revogou as licenças gratuitas; código aberto, de linha de comando. **GitHub** hospeda repositórios Git como serviço (alternativas: GitLab, BitBucket).
- **Monorepos** (10.2.1; Google, Facebook, Microsoft): mudanças **atômicas** e **refactorings em larga escala** num só commit (ex.: renomear função utilitária usada por todos os sistemas).

```mermaid
flowchart LR
    subgraph CEN["VCS centralizado: CVS, svn"]
        direction TB
        SRV[("Servidor: único repositório e histórico")]
        CA["Desenvolvedor A: só cópia de trabalho"]
        CB["Desenvolvedor B: só cópia de trabalho"]
        CC["Desenvolvedor C: só cópia de trabalho"]
        CA -->|"checkout e commit exigem rede"| SRV
        CB -->|"checkout e commit exigem rede"| SRV
        CC -->|"checkout e commit exigem rede"| SRV
    end
    subgraph DIS["VCS distribuído: git, Mercurial"]
        direction TB
        CEN2[("Repositório central: versão de referência")]
        DA[("Desenvolvedor A: repositório local completo, commit offline")]
        DB[("Desenvolvedor B: repositório local completo, commit offline")]
        DC[("Desenvolvedor C: repositório local completo, commit offline")]
        DA <-->|"push e pull"| CEN2
        DB <-->|"push e pull"| CEN2
        DC <-->|"push e pull"| CEN2
        DA <-.->|"sincronização direta entre pares"| DB
    end
```

- **Questão típica (cap. 10, Exercício 3: duas vantagens de um DVCS como o git):** (1) permite trabalhar e fazer commits **offline**, porque cada desenvolvedor tem um repositório completo local, enquanto no CVS/svn todo commit depende do servidor; (2) commits são **mais rápidos** e podem ser **mais frequentes**, inclusive parciais, sem afetar o repositório central até o push. Também vale a **sincronização entre pares** (hierarquias de repositórios).
