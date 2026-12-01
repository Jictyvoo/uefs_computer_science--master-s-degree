# Fichamento - Cap. 8: Testes

- **Obra:** VALENTE, Marco Tulio. *Engenharia de Software Moderna: Princípios e Práticas para Desenvolvimento de Software com Produtividade*. 2020. Cap. 8 (versão HTML, engsoftmoderna.info).
- **Epígrafe:** "Code without tests is bad code." - Michael Feathers.
- **Estrutura:** 8.1 Introdução · 8.2 Testes de Unidade · 8.3 Princípios e Smells · 8.4 Cobertura de Testes · 8.5 Testabilidade · 8.6 Mocks · 8.7 Desenvolvimento Dirigido por Testes (TDD) · 8.8 Testes de Integração · 8.9 Testes de Sistema · 8.10 Outros Tipos de Testes.

## Ideia central

Com os métodos ágeis, **teste** deixou de ser uma fase final, manual e entregue a uma equipe separada e passou a ser uma atividade **automatizada**, contínua e de responsabilidade do **próprio desenvolvedor**, que escreve código para testar suas classes (programas **auto-testáveis**), às vezes antes delas. Testes deixaram de servir só para achar bugs: também protegem contra **regressões** (inclusive durante **refactorings**) e **documentam** o código de produção. O capítulo organiza os testes automatizados pela **pirâmide de testes** (Mike Cohn): muitos **testes de unidade** na base (~70%), menos **testes de integração/serviços** no meio (~20%) e poucos **testes de sistema/ponta a ponta** no topo (~10%). O foco são os testes de unidade: JUnit, princípios **FIRST**, **test smells**, **cobertura** (comandos e branches), **testabilidade**, **mocks** e **TDD** (ciclo vermelho-verde-refatorar). Fecha com integração, sistema e outros tipos: caixa-preta/caixa-branca, seleção de dados (classes de equivalência, valor limite), aceitação (alfa/beta) e requisitos não funcionais.

## Resumo por seção

### 8.1 Introdução

- **No modelo cascata**: testes numa fase separada, após a codificação; **equipe separada**; testes frequentemente **manuais**; objetivo apenas detectar bugs antes da produção.
- **Com métodos ágeis**: (1) testes **automatizados**, escritos pelo desenvolvedor junto com as classes (programas auto-testáveis); (2) escritos durante ou até **antes** das classes; (3) sem grandes equipes de testes: **quem implementa a classe implementa seus testes**; (4) novas funções além de detectar bugs: verificar que nada quebrou após mudanças em outra parte e servir de **documentação**.
- Epígrafe de Feathers: código sem testes é de baixa qualidade ou até **código legado**. Foco em testes **automatizados**, pois os manuais são demorados, caros e precisam ser repetidos a cada mudança.
- **Pirâmide de testes** (Mike Cohn), por **granularidade**:
  - **Testes de unidade** (base): pequenas partes do código, normalmente **uma classe**; simples, rápidos, a maioria dos testes.
  - **Testes de integração** ou **de serviços** (meio): uma **funcionalidade ou transação completa**, com várias classes de pacotes distintos e componentes externos (ex.: BD); mais esforço e mais lentos.
  - **Testes de sistema** ou **de interface com o usuário** (topo): simulam uma sessão de uso por um usuário real; **ponta a ponta** (*end-to-end*), mais caros, lentos, menos numerosos e **frágeis**.
- Proporção recomendada: **70%** unidade, **20%** serviços, **10%** sistema.

```mermaid
flowchart TB
    S["Testes de sistema / ponta a ponta (~10%)<br/>simulam um usuário real pela interface<br/>mais lentos, caros e frágeis"]
    I["Testes de integração / serviços (~20%)<br/>funcionalidade completa, várias classes<br/>dependências reais: BD, serviços remotos"]
    U["Testes de unidade (~70%)<br/>uma classe, isolada do resto do sistema<br/>simples, rápidos e numerosos"]
    S --- I
    I --- U
```

- Subindo na pirâmide aumentam escopo, custo, tempo de execução e fragilidade; descendo aumentam quantidade, rapidez do feedback e facilidade de localizar a causa de uma falha.
- **Terminologia** (Seç. 1.2.4): **defeito** (ou **bug**, informal) = código em desacordo com a especificação; **falha** (*failure*) = o código defeituoso é executado e produz resultado incorreto. Nem todo defeito gera falha (ex. do cap. 1: `if (condicao) area = pi * raio * raio * raio;` só falha quando `condicao` é verdadeira). **Erro** e **falta** (*fault*) são sinônimos de defeito. No JUnit, **falha** é o teste cujo `assert` não foi satisfeito.

### 8.2 Testes de Unidade

- **Testes de unidade** = testes automatizados de pequenas unidades de código, normalmente classes, testadas **de forma isolada**: um programa que chama métodos de uma classe e verifica se retornam o esperado. Não há correspondência 1 para 1 entre classes e testes (C1 pode ter T1 e T2; C2 pode não ter nenhum).
- **Frameworks xUnit** (*x* = linguagem): o primeiro foi o **sUnit** (Kent Beck, Smalltalk, fim dos anos 80); o **JUnit**, de Beck e Erich Gamma (1997, numa viagem de avião). Testes escritos **na mesma linguagem** do sistema. O capítulo usa JUnit 4.12.
- Convenções: classe de teste com sufixo `Test` (`StackTest`); métodos de teste (1) **públicos**, (2) **sem parâmetros**, (3) com **`@Test`**.
- Exemplo do livro (classe `Stack` e seu teste, versão resumida):

```java
public class Stack<T> {
  private ArrayList<T> elements = new ArrayList<T>();
  private int size = 0;
  public int size() { return size; }
  public boolean isEmpty() { return (size == 0); }
  public void push(T elem) { elements.add(elem); size++; }
  public T pop() throws EmptyStackException {
    if (isEmpty())
      throw new EmptyStackException();
    T elem = elements.remove(size - 1);
    size--;
    return elem;
  }
}

public class StackTest {
  Stack<Integer> stack;

  @Before
  public void init() { stack = new Stack<>(); }

  @Test
  public void testEmptyStack() { assertTrue(stack.isEmpty()); }

  @Test
  public void testPushPopStack() {
    stack.push(10);
    stack.push(20);
    stack.push(30);
    int result = stack.pop();
    result = stack.pop();
    assertEquals(20, result);
  }

  @Test(expected = java.util.EmptyStackException.class)
  public void testEmptyStackException() {
    stack.push(10);
    int result = stack.pop();
    result = stack.pop();
  }
}
```

- **Estrutura de um teste**: (1) criar a **fixture** (instanciar e inicializar os objetos); (2) chamar o método testado; (3) verificar o resultado com **`assert`** (`assertTrue`, `assertFalse`, `assertEquals`...).
- *Run as Test* roda só os testes. **Barra verde** = todos passaram (0,025 s no exemplo); **barra vermelha** = algum falhou (ex.: `size` iniciado com 1), com a linha do `assert`. A versão completa de `StackTest` tem cinco testes.
- **`@Before`**: roda antes de **cada** `@Test`, evitando repetir a fixture; cada teste roda numa **instância nova** da classe de teste (para cada TC, para cada `m` com `@Test`: `o = new TC()`, `o.b()` do `@Before`, `o.m()`).
- **Teste de exceção**: sem `assert` (seria código morto após a exceção); `@Test(expected = EmptyStackException.class)` passa só se a exceção for levantada.

#### 8.2.1 Definições

- **Teste** (*test method*): método com `@Test`. **Fixture**: estado (dados, objetos) exercitado pelos testes; da indústria, equipamento que **fixa** a peça. **Caso de teste** (*test case*): classe com os métodos de teste (antes herdava de `TestCase`). **Suíte de testes**: conjunto de casos de teste. **SUT** (*System Under Test*): o que está sendo testado; também **código de produção**.

#### 8.2.2 Quando Escrever Testes de Unidade?

- (1) **Depois** de implementar uma pequena funcionalidade (programar um pouco, testar, programar mais...); (2) **antes** do código de produção, que é o **TDD** (Seç. 8.7); (3) ao receber um **relato de bug**: escrever um teste que o reproduz (falha), corrigir, e o teste passa e fica na suíte; (4) ao **depurar**: em vez de `System.out.println`, escrever um teste.
- **Não recomendável**: deixar todos os testes para o fim, como no Waterfall (saem apressados ou nem saem), nem entregá-los a **outro time ou empresa**; quem desenvolve a classe escreve seus testes.

#### 8.2.3 Benefícios

- **(1) Encontrar bugs cedo**: ainda no desenvolvimento, antes da produção, onde os custos de correção e os prejuízos são maiores. Com bons testes, é mais difícil que usuários sejam surpreendidos por bugs.
- **(2) Rede de proteção contra regressões**: **regressão** = uma modificação (corrigir bug, nova funcionalidade ou **refatoração**) introduz um bug em algo que funcionava. Após cada mudança, roda-se a suíte; se algum teste que passava começa a falhar, a regressão é detectada.
- **(3) Documentação e especificação** do código de produção: lendo `StackTest` entende-se o comportamento de `Stack`; antes de manter código pouco familiar, o desenvolvedor costuma começar pelos testes.
- **Relação com refactoring** (cap. 9): refatorar muda a estrutura sem mudar o comportamento observável; sem testes, não há como saber rapidamente se algo quebrou. Os testes de unidade são a **rede de segurança** que torna o refactoring seguro: roda-se a suíte a cada pequeno passo e ela deve continuar verde. Sem suíte, evita-se refatorar e a complexidade se acumula (Ousterhout, no cap. 9). Mão dupla: refactorings melhoram a **testabilidade** (extrair `IMCModel` ou `syncPI`, Seç. 8.5), o código de teste também é refatorado (8.3.2) e no TDD refatorar é etapa do ciclo (8.7).
- Outros benefícios ao longo do capítulo: **melhor design** (testar isoladamente exige classes coesas, desacopladas, com interfaces simples); **feedback rápido** (milissegundos); **localização precisa** da falha.
- Mundo Real: provavelmente a prática ágil de maior impacto. **Google**: todo código de produção deve ter testes de unidade e a ferramenta de revisão destaca código sem testes. **Facebook**: engenheiros testam o código novo, que passa por testes de regressão automáticos no *commit* e *push*.

### 8.3 Princípios e Smells

#### 8.3.1 Princípios FIRST

- **F - Rápidos (*Fast*)**: rodam em milissegundos, para serem executados com frequência e dar feedback rápido sobre bugs e regressões. Se não for possível, dividir a suíte: testes rápidos (frequentes) e demorados (ex.: uma vez por dia).
- **I - Independentes (*Independent*)**: a ordem não importa; T1 seguido de T2 dá o mesmo resultado que T2 seguido de T1, e podem até rodar concorrentemente. Um teste não deve alterar estado global usado por outro.
- **R - Determinísticos (*Repeatable*)**: executado *n* vezes, T sempre passa ou sempre falha. Os não determinísticos são **testes flaky** (erráticos); **concorrência** é a principal causa. Ex.: testar `asyncPI(10, resultado)` com `Thread.sleep(1000)` antes do `assertEquals`: passa se o cálculo terminar em 1 s, falha se demorar mais. Alternativa: testar a versão **síncrona**, extraída por refactoring (8.5.2). No **Google**, cerca de **16%** dos testes eram flaky. Atrasam o desenvolvimento (investiga-se um **alarme falso**) e minam a confiança na suíte.
- **S - Auto-verificáveis (*Self-checking*)**: resultado binário na IDE (verde/vermelho), sem conferir saídas manualmente; ao falhar, localiza-se o `assert`.
- **T - Escritos o quanto antes (*Timely*)**: se possível antes do código testado (TDD).

#### 8.3.2 Test Smells

- **Test smells**: estruturas preocupantes no código de testes, a princípio a evitar; adaptação dos *code smells* (cap. 9).
- **Teste Obscuro**: longo, complexo, difícil de entender; como testes também documentam, devem ter lógica clara e, idealmente, testar **um único requisito**.
- **Teste com Lógica Condicional**: tem `if` ou laços, isto é, código que pode ou não executar; o ideal são testes **lineares**.
- **Duplicação de Código em Testes**: código repetido em vários métodos de teste (o `@Before` é um remédio).
- Smells são **alertas**, não proibições absolutas: refletir se não dá para ter um teste menor, linear e sem duplicação. Código de teste também deve ser **refatorado** com frequência.

#### 8.3.3 Número de assert por Teste

- Alguns autores recomendam **no máximo um `assert` por teste**: separar `testEmptyStack` e `testNotEmptyStack` é mais legível e, quando falha, há um só motivo possível.
- Não ser dogmático. Exceções: (1) verificar vários campos de um mesmo objeto (`getBook(1234)` com quatro `assertEquals` para título, autor, ano e editora); (2) método simples testado com várias entradas (`Strings.repeat` do Guava com 0, 1, 2 e 3 repetições).

### 8.4 Cobertura de Testes

- **Cobertura de testes**: métrica que ajuda a definir quantos testes escrever; percentual de comandos executados pelos testes: **cobertura = comandos executados pelos testes / total de comandos do programa**.
- Ferramentas (ex.: a da IDE Eclipse) colorem o código: **verde** = coberto; **amarelo** = desvio (`if`) em que só um dos caminhos foi exercitado; **vermelho** = não coberto.
- Exemplo: os cinco testes de `StackTest` dão **100%** de cobertura de `Stack`; sem `testEmptyStackException`, cai para **92,9%** (52 de 56 instruções de bytecode; em Java, as ferramentas instrumentam o bytecode). O `if (isEmpty())` fica amarelo (só o caminho falso) e o `throw` fica vermelho.

#### 8.4.1 Qual a Cobertura de Testes Ideal?

- Não há número mágico (depende da complexidade e da criticidade). Em geral **não precisa ser 100%**: há métodos triviais (getters/setters) e difíceis de testar (interface, código assíncrono). Em vez de meta fixa, **monitorar a evolução** da cobertura e analisar os trechos não cobertos.
- Valores de referência: times que valorizam testes atingem facilmente cerca de **70%**; abaixo de **50%** é preocupante; com **TDD**, normalmente acima de **90%**, mas raramente 100%.
- Mundo Real (Google, 2014): mediana de **78%** de cobertura de comandos; recomendação de **85%** para a maioria dos sistemas, "não escrita em pedra"; variava por linguagem: C++ um pouco abaixo de 60%, Python um pouco acima de 80%.
- Cobertura alta **não garante ausência de bugs**: um teste pode executar um comando sem verificar o resultado correto, e uma regra que falta no código não aparece como linha descoberta (Dijkstra: testes mostram a presença de bugs, não sua ausência).

#### 8.4.2 Outras Definições de Cobertura de Testes

- **Cobertura de funções** (% de funções executadas); **cobertura de chamadas de funções** (% das linhas que chamam funções que são exercitadas); **cobertura de branches** (% de desvios executados; todo `if` gera dois branches, verdadeiro e falso).
- **Cobertura de comandos = C0**; **cobertura de branches = C1**.
- Exemplo: `abs(int x) { if (x < 0) { x = -x; } return x; }` testado só com `assertEquals(1, m.abs(-1))`: **100% de comandos**, mas **50% de branches** (só a condição verdadeira). Para 100% de branches, acrescentar `assertEquals(1, m.abs(1))`. Logo, **cobertura de branches é mais rigorosa** que a de comandos.

### 8.5 Testabilidade

- **Testabilidade**: quão fácil é implementar testes para um sistema. O **projeto do código de produção** deve favorecer os testes (***design for testability***). Código que segue o cap. 5 (coesão alta, acoplamento baixo, SRP, separação apresentação/modelo, inversão de dependências, Demeter) tende a ter **boa testabilidade**.
- **Exemplo: Servlet** `IMCServlet.doGet(HttpServletRequest, HttpServletResponse)` calcula `p / (a * a)` e imprime: testabilidade **baixa** (exige criar objetos de Servlet, que dependem de outros tipos). Solução: extrair a lógica para `IMCModel.calculaIMC(String p1, String a1)`, separando **apresentação** de **domínio**.
- **Exemplo: Chamada assíncrona** `asyncPI(int prec, TaskResult task)` calcula PI numa thread: difícil de testar sem `sleep` (flaky). Solução: extrair `syncPI(int prec)` e testar só ela. Lição: é melhor **extrair uma função fácil de testar** (Extrair Método) do que deixar o código sem testes.

### 8.6 Mocks

- **Aviso**: no capítulo, **mock** é usado como sinônimo de **stub** (a distinção vem em 8.6.2).
- **Exemplo motivador**: `BookSearch.getBook(int isbn)` chama `rbs.search(isbn)` de um `BookService` (interface que abstrai uma API REST ou BD remoto), recebe um JSON e cria um `Book` com o título.
- **Problema**: testar `getBook` com o serviço real (1) aumenta o escopo do teste para além de uma unidade e (2) deixa o teste **lento** (disco, rede), violando o *Fast* do FIRST.
- **Solução**: um **mock** = objeto que **emula** o objeto real só para permitir o teste; implementa a mesma interface, com implementação parcial e trivial:

```java
class MockBookService implements BookService {
  public String search(int isbn) {
    if (isbn == 1234)
      return BookConst.ESM;
    return BookConst.NULLBOOK;
  }
}

public class BookSearchTest {
  @Test
  public void testGetBook() {
    BookSearch bs = new BookSearch(new MockBookService());
    String titulo = bs.getBook(1234).getTitulo();
    assertEquals("Eng Soft Moderna", titulo);
  }
}
```

- O que o teste testa? Não o acesso ao serviço remoto (requisito extenso demais para teste de unidade), mas a lógica de **instanciar um `Book` a partir do JSON**. Pode-se ampliar o mock para responder por mais ISBNs.
- Repare que o mock só é possível porque `BookSearch` recebe um `BookService` (interface) no construtor: injeção de dependência e **inversão de dependências** (cap. 5) aumentam a testabilidade.

#### 8.6.1 Frameworks de Mocks

- Frameworks como o **Mockito** criam mocks por **reflexão computacional**, sem escrever classes de mock à mão: `service = Mockito.mock(BookService.class);`.
- O mock nasce vazio e é "programado" com uma pequena **linguagem de domínio específico** na sintaxe de Java:

```java
when(service.search(anyInt())).thenReturn(BookConst.NULLBOOK);
when(service.search(1234)).thenReturn(BookConst.ESM);
```

- Regra geral (qualquer inteiro retorna `NULLBOOK`) e exceção (1234 retorna `ESM`).

#### 8.6.2 Mocks vs Stubs

- **Gerard Meszaros**: **mocks** verificam o **estado** e também o **comportamento** do SUT; se verificam só o estado, são **stubs**. O livro não faz a distinção (sutil demais para o custo).
- **Teste comportamental** ou **teste de interação**: verifica eventos ocorridos no SUT. Ex.: `Mailer m = mock(Mailer.class); sut.someBusinessLogic(m); verify(m).send(anyString());`: o `verify` do Mockito checa se `send` foi chamado ao menos uma vez.
- **Objetos dublê** (*test doubles*, termo inspirado nos dublês de atores): mocks e stubs são casos especiais, ao lado de:
  - **Dummy**: passado como argumento mas **não usado**; só satisfaz o sistema de tipos.
  - **Fake**: implementação **mais simples** que a real e funcional; ex.: simular em memória, com tabelas hash, um objeto de acesso a BD.

```mermaid
flowchart TB
    D["Objetos dublê<br/>substituem dependências reais no teste"]
    D --> DM["Dummy<br/>só preenche um parâmetro, não é usado"]
    D --> FK["Fake<br/>implementação simplificada e funcional<br/>ex.: repositório em memória com hash"]
    D --> ST["Stub<br/>respostas pré-programadas<br/>verifica-se o estado do SUT"]
    D --> MK["Mock<br/>também verifica o comportamento<br/>ex.: verify(m).send(...)"]
```

- Ilustração de **fake** para o mesmo `BookService`:

```java
class FakeBookService implements BookService {
  private Map<Integer, String> livros = new HashMap<>();
  public void add(int isbn, String json) { livros.put(isbn, json); }
  public String search(int isbn) { return livros.getOrDefault(isbn, BookConst.NULLBOOK); }
}
```

#### 8.6.3 Exemplo: Servlet

- Com mocks, testa-se a `IMCServlet` inteira (adaptado de Dave Thomas e Andy Hunt): mocks de `HttpServletRequest` e `HttpServletResponse`; um `StringWriter` dentro de um `PrintWriter` (**Decorador**, cap. 6) e `when(res.getWriter()).thenReturn(pw)` desviam a saída para uma string; programa-se `peso` = "82" e `altura` = "1.80", chama-se `doGet` e verifica-se `assertEquals("IMC: 25.3\n", sw.toString())`.
- **Desvantagens dos mocks**: (1) **aumentam o acoplamento entre teste e método testado**: sem mocks o teste se acopla só à assinatura; com mocks depende de estruturas internas e fica **mais frágil** (se a mensagem de saída mudar, o `assertEquals` muda); (2) não são "mockáveis" **classes e métodos finais, métodos estáticos e construtores**; (3) um mock infiel ao objeto real pode esconder um bug que só aparece na integração (exercício 9).

### 8.7 Desenvolvimento Dirigido por Testes (TDD)

- **TDD** (*Test-Driven Development*), prática do **XP**: dado um teste T para uma classe C, **T é escrito antes de C** (***Test-First Development***). O teste falha; escreve-se o código que o faz passar, mesmo trivial; depois ele é refinado e **refatorado**.
- **Três objetivos**: (1) evitar que se **esqueça de escrever testes** (o teste é a primeira atividade de qualquer tarefa); (2) favorecer **alta testabilidade** (C é planejada para ser testável; cobertura normalmente acima de 90%); (3) **melhorar o design**: o desenvolvedor é o primeiro **usuário** da classe (T é cliente de C), o que leva a interfaces simples, nomes legíveis e poucos parâmetros.
- **Ciclo de três estados**:
  - **Vermelho**: teste que falha; já é uma vitória, pois é uma **especificação** do que implementar. O código deve **compilar** (ao menos o esqueleto da classe).
  - **Verde**: implementar até o teste passar, em pequenos passos (de início, até retornando constantes).
  - **Amarelo (refatorar)**: melhorar o projeto do código **e do teste** (duplicação, métodos longos...), mantendo os testes verdes; depois, parar ou reiniciar o ciclo.

```mermaid
flowchart LR
    V["Vermelho<br/>escrever um teste que falha<br/>o código apenas compila"]
    G["Verde<br/>escrever o código mínimo<br/>para o teste passar (baby steps)"]
    R["Amarelo: refatorar<br/>melhorar código e teste<br/>com os testes ainda verdes"]
    V --> G
    G --> R
    R -->|"nova funcionalidade"| V
```

#### 8.7.1 Exemplo: Carrinho de Compras

- Livraria virtual: `Book` (título, preço, isbn) e `ShoppingCart` (adicionar livro, total, remover livro).
- **Vermelho**: decide-se a interface e escreve-se `testAddGetTotal` (dois livros de 10 e 20, `assertEquals(30.0, cart.getTotal())`). Como não compila, criam-se `Book` e um `ShoppingCart` mínimo, com `getTotal()` retornando `0.0`: o teste compila, executa e **falha**.
- **Verde**: primeiro, `getTotal()` retorna `30.0` (incorreto, mas o teste passa). São os ***baby steps*** do XP: avanços sempre pequenos. Depois, implementação realista: `ArrayList<Book> items`, atributo `total`, `add` acumula `b.price`.
- **Amarelo**: aplicar propriedades e princípios dos capítulos anteriores: encapsular os campos públicos de `Book` com `get`/`set`. Fecha-se uma volta do ciclo **vermelho-verde-refatorar**; o próximo requisito (remover livro) começa outro ciclo.

### 8.8 Testes de Integração

- **Testes de integração** ou **testes de serviços**: nível intermediário da pirâmide; exercitam um **serviço completo** (funcionalidade de maior granularidade), com mais classes, às vezes de pacotes distintos, e **dependências e sistemas reais** (bancos de dados, serviços remotos). **Não faz mais sentido usar mocks ou stubs**. Levam mais tempo e são executados com menor frequência.
- O que testam é justamente a **interação/interfaces entre os componentes** que os testes de unidade verificaram isoladamente: um mock pode esconder uma divergência entre o que A espera e o que B realmente faz.
- **Exemplo: Agenda de Compromissos**: `AgendaFacade(DB db)` com `addAppointment`, `removeAppointment`, `listAppointments`. O teste cria um BD real com tabelas vazias (`DB.create()`), adiciona três compromissos, lista e verifica `assertEquals(3, apps.length)`.
- Observações: (1) o **JUnit** serve tanto para unidade quanto para integração; (2) é de integração porque usa **dependência real** (BD); exercita os principais serviços, mas **não a interface gráfica**, por isso ainda não é teste de sistema.

### 8.9 Testes de Sistema

- **Testes de sistema** (topo da pirâmide), também chamados **testes ponta a ponta** (*end-to-end*) ou **testes de interface**: simulam o uso do sistema por um **usuário real**. São os mais caros, de maior esforço e mais lentos.
- **Exemplo: Web com Selenium**: robôs que abrem páginas, preenchem formulários, clicam e verificam respostas; o exemplo abre o Firefox (`new FirefoxDriver()`), navega até o Google, acha o campo `"q"` (`findElement(By.name("q"))`), digita "software", submete e espera o título da página de resultados (`WebDriverWait` de 8 s).
- Dificuldades: API mais complexa que a do JUnit; *timeouts* de páginas lentas; **fragilidade** (se o campo "q" mudar de nome, o teste quebra). Ainda assim, vencem o teste manual.
- **Exemplo: compilador**: teste de sistema conceitualmente mais simples (arquivo de entrada → arquivo de saída): vários programas P na linguagem X, com entradas e saídas esperadas; compila-se cada P, executa-se e compara-se a saída.
- Desvantagem: é **mais difícil localizar o código responsável** pela falha (sabe-se que um programa compilado está errado, não qual unidade do compilador errou).

### 8.10 Outros Tipos de Testes

#### 8.10.1 Testes Caixa-Preta e Caixa-Branca

- **Caixa-preta** (**testes funcionais**): escritos só com base na **interface** do SUT (nome, parâmetros, tipos, exceções de um método). **Caixa-branca** (**testes estruturais**): consideram o **código e a estrutura interna** do SUT.
- Testes de unidade podem ser de ambos os tipos: caixa-preta se escritos só a partir da interface; caixa-branca se consideram a cobertura (desvios cobertos ou não). Unidade é granularidade; caixa-preta/branca é técnica.
- **TDD** também escapa da dicotomia. Kent Beck: testes de TDD, escritos antes do código, poderiam ser caixa-preta, mas ele se inspira para o próximo teste analisando o código já implementado, o que é característica de caixa-branca.

#### 8.10.2 Seleção de Dados de Teste

- **Partição em classes de equivalência**: dividir as entradas em conjuntos com a mesma chance de revelar um bug e testar um valor de cada. Ex.: imposto de renda com quatro faixas (7,5%, 15%, 22,5%, 27,5%) → quatro salários, um por faixa.
- **Análise de valor limite** (*Boundary Value Analysis*): testar os limites de cada classe e os valores imediatamente antes/depois, pois bugs costumam estar nas fronteiras. Para a 1ª faixa (1.903,99 a 2.826,65): 1.903,98; 1.903,99; 2.826,65; 2.826,66.
- **Testes exaustivos** são impossíveis na prática (infinitos programas para um compilador; séculos para todos os pares de inteiros). **Testes randômicos** em geral não são recomendados: repetem classes e deixam outras sem teste.

#### 8.10.3 Testes de Aceitação

- Realizados **pelo cliente, com dados do cliente**; determinam se ele aceita a implementação e o sistema pode entrar em produção. Nos métodos ágeis, uma história só está completa após passar nos testes de aceitação ao final do sprint (cap. 2).
- Diferenças em relação aos anteriores: (1) são **manuais**, feitos pelos clientes finais; (2) não são só **verificação** ("fizemos o sistema corretamente?", conforme a especificação), mas também **validação** ("fizemos o sistema correto?", o que o cliente pediu e precisa).
- **Testes alfa**: alguns usuários, em **ambiente controlado** (ex.: máquina do desenvolvedor). **Testes beta**: grupo maior de usuários, **fora** de ambiente controlado.

#### 8.10.4 Testes de Requisitos Não-Funcionais

- Os testes anteriores (exceto aceitação) verificam **requisitos funcionais** e buscam bugs. Também se testam requisitos não funcionais: **desempenho** (carga, ex.: simular uma Black Friday num e-commerce), **usabilidade** (observar usuários reais usando a interface) e **falhas** (simular eventos anormais, como a queda de serviços ou de um data center inteiro).

### Comparação: unidade × integração × sistema

| Aspecto | Unidade | Integração (serviços) | Sistema (ponta a ponta, interface) |
|---------|---------|-----------------------|------------------------------------|
| Escopo | Uma classe (pequena unidade), isolada | Um serviço/funcionalidade completa: várias classes, pacotes distintos, e as interfaces entre eles | O sistema inteiro, como um usuário real o usa |
| Dependências | Substituídas por mocks/stubs quando externas ou lentas | Reais (BD, serviços remotos); mocks não fazem mais sentido | Reais, incluindo a interface com o usuário |
| Velocidade e frequência | Milissegundos; rodam após cada mudança | Mais lentos; rodam com menor frequência | Os mais lentos |
| Custo/esforço | Baixo; simples de escrever | Maior | O maior; API mais complexa (ex.: Selenium) |
| Fragilidade | Baixa (acoplam-se à assinatura; mocks aumentam a fragilidade) | Média | Alta: pequenas mudanças na interface quebram o teste |
| Localização da falha | Precisa (classe e `assert`) | Intermediária | Difícil (ex.: qual unidade do compilador errou?) |
| Quantidade na pirâmide | Base, ~70% | Meio, ~20% | Topo, ~10% |
| Exemplo do capítulo | `StackTest`, `BookSearchTest` (JUnit, Mockito) | `AgendaFacade` com BD real (JUnit) | Busca no Google (Selenium); compilador |

## Conceitos e termos em destaque

| Termo | Definição resumida | Seção |
|-------|--------------------|-------|
| Pirâmide de testes (Mike Cohn) | Unidade (~70%), integração/serviços (~20%), sistema/interface (~10%) | 8.1 |
| Defeito / bug / falha | Código em desacordo com a especificação / sinônimo informal / resultado incorreto ao executar o defeito | 8.1 (e 1.2.4) |
| xUnit; JUnit; `@Test`; `@Before`; `assert` | Frameworks de teste de unidade; marca teste; roda antes de cada teste; verifica resultado | 8.2 |
| Fixture; caso de teste; suíte; SUT | Estado fixado; classe de testes; conjunto de casos; sistema sob teste | 8.2.1 |
| Regressão | Mudança que quebra algo que funcionava | 8.2.3 |
| Benefícios dos testes de unidade | Bugs cedo, rede contra regressões (viabiliza refactoring), documentação; design, feedback rápido | 8.2.3 |
| FIRST; teste flaky | Fast, Independent, Repeatable, Self-checking, Timely; resultado não determinístico (concorrência) | 8.3.1 |
| Test smells | Teste Obscuro, Teste com Lógica Condicional, Duplicação de Código em Testes | 8.3.2 |
| Cobertura de testes; C0 / C1 | Comandos executados / total (~70% bom, < 50% preocupante, TDD > 90%); comandos / branches | 8.4 |
| Testabilidade; *design for testability* | Projetar o código de produção para ser fácil de testar | 8.5 |
| Mock / stub; Mockito | Objeto que emula o real; mock também verifica comportamento (`verify`); `when`/`thenReturn` | 8.6 |
| Objetos dublê: dummy, fake, stub, mock | Não usado / implementação simplificada / respostas prontas / verifica interações | 8.6.2 |
| TDD; vermelho-verde-refatorar; baby steps | Teste antes do código; ciclo do TDD; avanços pequenos | 8.7 |
| Teste de integração (de serviços) | Funcionalidade completa com dependências reais, sem mocks | 8.8 |
| Teste de sistema (ponta a ponta, de interface) | Simula um usuário real; caro, lento e frágil | 8.9 |
| Caixa-preta (funcional) / caixa-branca (estrutural) | Baseado na interface / na estrutura interna | 8.10.1 |
| Classes de equivalência; valor limite | Um valor por classe; testar as fronteiras | 8.10.2 |
| Aceitação; alfa / beta; verificação × validação | Pelo cliente, manual; ambiente controlado / fora dele; sistema feito corretamente × sistema correto | 8.10.3 |
| Desempenho, usabilidade, falhas | Testes de requisitos não funcionais | 8.10.4 |

## Citações para guardar

- Michael Feathers: "Code without tests is bad code." (epígrafe)
- Dijkstra (cap. 1, base do capítulo): "Testes de software mostram a presença de bugs, mas não a sua ausência."
- Google: "Todo código de produção deve ter testes de unidade e nossa ferramenta de revisão de código automaticamente destaca código submetido sem os correspondentes testes." (8.2.3)
- Sobre testabilidade: "é melhor testar a parte de domínio do sistema do que deixar o código inteiramente descoberto de testes." (8.5.1)
- Kent Beck: "No contexto de TDD, uma dicotomia incorreta ocorre entre testes caixa-preta e testes caixa-branca." (8.10.1)
- Ousterhout (citado no cap. 9): "Testes, particularmente testes de unidade, desempenham um papel importante no projeto de software porque eles facilitam a realização de refactorings. Sem uma suíte de testes, torna-se arriscado realizar mudanças estruturais em um sistema."

## Exercícios de fixação

| Q | Seção | Resposta resumida |
|---|-------|-------------------|
| 1 | 8.1, 8.2, 8.8 | **Unidade e integração** (última alternativa). Verificar "diversos componentes individualmente" = **testes de unidade** (cada classe isolada); verificar "as interfaces entre eles" = **testes de integração** (componentes reais interagindo). Não é sistema, pois não se fala em simular o usuário pela interface do sistema completo, nem aceitação, que é feita pelo cliente. |
| 2 | 8.2.3 (e cap. 9) | (1) **Detectar bugs cedo**, ainda no desenvolvimento, antes da produção, onde corrigir custa mais; (2) **rede de proteção contra regressões**: rodando a suíte após cada mudança (correção, nova funcionalidade ou **refatoração**), detecta-se o que deixou de funcionar; é isso que torna o refactoring seguro; (3) **documentação/especificação** do código de produção (ler `StackTest` explica `Stack`). Outros aceitáveis: melhor design e testabilidade, feedback rápido, localização precisa da falha. Resposta discursiva modelo abaixo. |
| 3 | 8.2 | Classe `FibTest` com `@Test` para os casos base (`fib(0) = 0`, `fib(1) = 1`) e para valores seguintes (`fib(2) = 1`, `fib(3) = 2`, `fib(4) = 3`, `fib(10) = 55`). Vários `assertEquals` num teste se justificam como no `Strings.repeat` (método simples, várias entradas). Código abaixo. |
| 4 | 8.2, 8.3.2 | O original tem lógica condicional (`try`/`catch` + flag `sucesso`), é obscuro e mistura fixture e `assert`. Versão simples: `@Test(expected = EmptyStackException.class)` e só `new Stack<>()` seguido de `pop()`. Código abaixo. |
| 5 | 8.2, 8.3 | Transformar cada bloco com `println` em um método `@Test` com `assert` (auto-verificável), usando `@Before` para criar a lista (evita duplicação): `assertTrue`/`assertFalse` para `isEmpty`; `assertEquals` para `size`, `get` e o valor removido; o teste 6 com `@Test(expected = IndexOutOfBoundsException.class)`. Código abaixo. |
| 6 | 8.4, 8.4.2 | Comandos: `if (x > 0)`, `x = 2 * x`, `if (y > 0)`, `y = 2 * y`; branches: x>0 V/F e y>0 V/F. **f(0,0)**: comandos 1/4 = **25%**; branches 1/4 = **25%** (só x>0 falso). **f(1,1)**: comandos 4/4 = **100%**; branches 2/4 = **50%** (x>0 e y>0 verdadeiros). **f(0,0) e f(1,1)**: comandos **100%**; branches 3/4 = **75%** (falta y>0 falso, ex.: f(1,0)). |
| 7 | 8.1, 8.4, 8.10.2 | (a) **Sim**: o requisito é nota **≥ 90**, mas o código usa `> 90`; a falha ocorre só com **nota = 90** (retorna `false`); erro de **valor limite**. (b) Com 85 e 95: comandos **100%** (3/3) e branches **100%** (2/2). (c) **Falsa**: o item (b) tem 100% de cobertura (até de branches) e o bug continua; cobertura indica que o comando foi executado, não que todas as entradas relevantes foram verificadas (Dijkstra). Testar o limite (89, 90, 91) revelaria o defeito. |
| 8 | 8.6.1 | `test1`: `assertEquals(10, list.size());`. `test2`: `assertEquals("Engenharia Software", result);`. O mock retorna exatamente o que foi programado com `when(...).thenReturn(...)`. |
| 9 | 8.6, 8.8 | A = `BookSearch` (converte o JSON em `Book`), B = `RemoteBookService` (API REST real), B' = `MockBookService`. O mock retorna `{ "titulo": "Eng Soft Moderna" }` e `getBook` lê `"titulo"`; o teste de unidade passa. Mas a API real devolve o campo como `"title"`; na integração, `obj.get("titulo")` lança exceção: o mock repetia a suposição errada de A. Mocks testam A contra uma **suposição** sobre B; a integração verifica a interface real. |

### Q2 - Resposta discursiva modelo (benefícios e relação com refactoring)

Testes de unidade verificam automaticamente pequenas unidades de código, normalmente uma classe, isoladas do resto do sistema. O primeiro benefício é **detectar bugs cedo**, ainda no desenvolvimento, antes da produção, onde corrigir custa mais; como rodam em milissegundos, podem ser executados a todo momento e apontam a classe e o `assert` que falharam. O segundo é a **rede de proteção contra regressões**: após qualquer mudança (correção, nova funcionalidade ou refatoração) roda-se a suíte, e um teste que passava e passa a falhar denuncia que algo deixou de funcionar. O terceiro é a **documentação executável**: os testes mostram como usar a classe e o comportamento esperado dela. Um quarto é o **melhor design**: para ser testada isoladamente, a classe precisa ser coesa, pouco acoplada e receber dependências por interfaces.

A **relação com refactoring** decorre do segundo benefício. Refatorar é alterar a estrutura interna sem alterar o comportamento observável; sem testes não há como confirmar isso rapidamente, e os desenvolvedores evitam refatorar, deixando a complexidade se acumular. Com testes de unidade, refatora-se em pequenos passos, rodando a suíte a cada um: se continua verde, o comportamento foi mantido. No sentido inverso, refactorings como extrair `IMCModel` da servlet ou `syncPI` de `asyncPI` aumentam a **testabilidade**, o código de teste também é refatorado, e no TDD refatorar é a terceira etapa do ciclo.

### Q3 - Teste de unidade para fib(n)

```java
public class FibTest {

  @Test
  public void testFibCasosBase() {
    assertEquals(0, Fib.fib(0));
    assertEquals(1, Fib.fib(1));
  }

  @Test
  public void testFibTermosSeguintes() {
    assertEquals(1, Fib.fib(2));
    assertEquals(2, Fib.fib(3));
    assertEquals(3, Fib.fib(4));
    assertEquals(55, Fib.fib(10));
  }
}
```

### Q4 - Teste de exceção simplificado

```java
@Test(expected = EmptyStackException.class)
public void testEmptyStackException() {
  Stack<Integer> stack = new Stack<>();
  stack.pop();
}
```

### Q5 - Testes de ArrayList em JUnit

```java
public class ArrayListTest {
  List<Integer> s;

  @Before
  public void init() { s = new ArrayList<>(); }

  @Test
  public void testListaVazia() { assertTrue(s.isEmpty()); }

  @Test
  public void testListaNaoVazia() { s.add(1); assertFalse(s.isEmpty()); }

  @Test
  public void testAddGet() {
    s.add(1); s.add(2); s.add(3);
    assertEquals(3, s.size());
    assertEquals(1, (int) s.get(0));
    assertEquals(2, (int) s.get(1));
    assertEquals(3, (int) s.get(2));
  }

  @Test
  public void testRemoveUltimo() {
    s.add(1); s.add(2); s.add(3);
    assertEquals(3, (int) s.remove(2));
    assertEquals(1, (int) s.get(0));
    assertEquals(2, (int) s.get(1));
  }

  @Test
  public void testRemoveUnico() {
    s.add(1);
    s.remove(0);
    assertEquals(0, s.size());
    assertTrue(s.isEmpty());
  }

  @Test(expected = IndexOutOfBoundsException.class)
  public void testRemoveIndiceInvalido() { s.add(1); s.add(2); s.remove(2); }
}
```

O cast `(int)` evita a ambiguidade entre `assertEquals(long, long)` e `assertEquals(Object, Object)` quando se compara um `int` com o `Integer` retornado por `get`.

## Referências

- COHN, Mike. *Succeeding with Agile: Software Development Using Scrum*. Addison-Wesley, 2009 (pirâmide de testes).
- MESZAROS, Gerard. *xUnit Test Patterns: Refactoring Test Code*. Addison-Wesley, 2007.
- BECK, Kent; GAMMA, Erich. Test-infected: programmers love writing tests. *Java Report*, 3(7):37-50, 1998.
- BECK, Kent. *Test-Driven Development: by Example*. Addison-Wesley, 2002.
- BECK, Kent. *Test-Driven Development Violates the Dichotomies of Testing*. Three Rivers Institute, 2007.
- THOMAS, Dave; HUNT, Andy. Mock Objects. *IEEE Software*, 2002.
- ANICHE, Maurício. *Testes automatizados de software: um guia prático*. Casa do Código, 2015.
- LANGR, Jeff; HUNT, Andy; THOMAS, Dave. *Pragmatic Unit Testing in Java 8 with JUnit*. O'Reilly, 2015.
