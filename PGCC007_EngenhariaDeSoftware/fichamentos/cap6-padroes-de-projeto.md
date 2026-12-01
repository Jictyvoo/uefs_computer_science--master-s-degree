# Fichamento - Cap. 6: Padrões de Projeto

- **Obra:** VALENTE, Marco Tulio. *Engenharia de Software Moderna: Princípios e Práticas para Desenvolvimento de Software com Produtividade*. 2020. Cap. 6 (versão HTML, engsoftmoderna.info).
- **Epígrafe:** "A design that doesn't take change into account risks major redesign in the future." - Gang of Four.
- **Estrutura:** 6.1 Introdução · 6.2 Fábrica · 6.3 Singleton · 6.4 Proxy · 6.5 Adaptador · 6.6 Fachada · 6.7 Decorador · 6.8 Strategy · 6.9 Observador · 6.10 Template Method · 6.11 Visitor · 6.12 Outros Padrões de Projeto · 6.13 Quando Não Usar Padrões de Projeto?

## Ideia central

**Padrões de projeto** são soluções testadas para problemas recorrentes de projeto orientado a objetos, descritas por **contexto**, **problema** e **solução**. Visam projetos **flexíveis e extensíveis** (*design for change*) e colocam em prática os princípios do cap. 5, sobretudo **Aberto/Fechado**, **Prefira Composição a Herança** e **Prefira Interfaces a Classes (DIP)**. O capítulo estuda dez padrões da Gangue dos Quatro (Fábrica, Singleton, Proxy, Adaptador, Fachada, Decorador, Strategy, Observador, Template Method e Visitor), comenta Iterador e Builder e alerta que padrões têm custo: o uso precipitado (**paternite**) piora o projeto. Cada padrão é apresentado como um código que funciona mas é inflexível, um requisito novo que exigiria esforço e o padrão que reduz esse esforço.

## Resumo por seção

### 6.1 Introdução

- Origem: **Christopher Alexander**, arquiteto (de construções) e professor de Berkeley, *A Pattern Language* (1977): "Cada padrão descreve um problema que sempre ocorre em nosso contexto e uma solução para ele, de forma que possamos usá-la um milhão de vezes."
- 1995: **Gamma, Helm, Johnson e Vlissides** (**Gang of Four**, GoF) adaptam a ideia para software: "Padrões de projeto descrevem objetos e classes que se relacionam para resolver um problema de projeto genérico em um contexto particular."
- Padrões viraram **vocabulário** ("usei uma fábrica", "resolvi com decoradores"), inclusive em documentação (ex.: `DocumentBuilderFactory`, da API de Java). Ajudam (1) a **implementar o próprio sistema** com soluções validadas e (2) a **entender sistemas de terceiros**.
- **Design for change**: projetar pensando nas mudanças inevitáveis; sem isso, corre-se o risco de profundo reprojeto.
- **23 padrões** em três categorias (em negrito, os estudados):
  - **Criacionais** (criação de objetos): **Abstract Factory** (6.2), Factory Method, **Singleton** (6.3), **Builder** (6.12), Prototype.
  - **Estruturais** (composição de classes e objetos): **Proxy** (6.4), **Adapter** (6.5), **Facade** (6.6), **Decorator** (6.7), Bridge, Composite, Flyweight.
  - **Comportamentais** (interação e divisão de responsabilidades): **Strategy** (6.8), **Observer** (6.9), **Template Method** (6.10), **Visitor** (6.11), Chain of Responsibility, Command, Interpreter, **Iterator** (6.12), Mediator, Memento, State.

### 6.2 Fábrica (criacional)

- **Contexto:** sistema distribuído; `f`, `g` e `h` fazem `new TCPChannel()`.
- **Problema:** em certas configurações será preciso **UDP**; o sistema **não atende ao Aberto/Fechado** quanto ao protocolo. O `new` exige o **nome literal da classe** e não aceita a classe como parâmetro (Java, C++, C#): é preciso **parametrizar a instanciação**.
- **Solução:** **método fábrica estático** que (1) só cria e retorna objetos e (2) oculta o tipo concreto atrás de uma **interface** (`Channel`). Variante de **Joshua Bloch**, não do GoF. Trocar o protocolo muda **um único ponto**: o método fábrica é um **"aspirador de `new`"**.
- **Fábrica Abstrata**: classe abstrata com **vários métodos fábrica** para uma **família de objetos relacionados** (`createChannel()`, `createPort()`), com subclasses `TCPProtocolFactory` e `UDPProtocolFactory`; o cliente recebe a fábrica como parâmetro.
- **Quando usar:** o tipo criado varia por configuração/cliente, ou objetos devem vir de uma mesma família. **Princípios:** Aberto/Fechado e Prefira Interfaces a Classes (DIP).

```java
class ChannelFactory {
  public static Channel create() {
    return new TCPChannel();
  }
}

void f() {
  Channel c = ChannelFactory.create();
}

void g(ProtocolFactory pf) {
  Channel c = pf.createChannel();
  Port p = pf.createPort();
}
```

```mermaid
classDiagram
    class Channel {
        <<interface>>
        +send(String msg) void
        +receive() String
    }
    class ChannelFactory {
        +create() Channel$
    }
    class Cliente {
        +f() void
    }
    Channel <|.. TCPChannel
    Channel <|.. UDPChannel
    ChannelFactory ..> TCPChannel : cria
    Cliente ..> ChannelFactory : chama create
    Cliente --> Channel : usa
```

```mermaid
classDiagram
    class ProtocolFactory {
        <<abstract>>
        +createChannel() Channel*
        +createPort() Port*
    }
    class TCPProtocolFactory {
        +createChannel() Channel
        +createPort() Port
    }
    class UDPProtocolFactory {
        +createChannel() Channel
        +createPort() Port
    }
    class Cliente {
        +f(ProtocolFactory pf) void
    }
    ProtocolFactory <|-- TCPProtocolFactory
    ProtocolFactory <|-- UDPProtocolFactory
    TCPProtocolFactory ..> TCPChannel : cria
    TCPProtocolFactory ..> TCPPort : cria
    UDPProtocolFactory ..> UDPChannel : cria
    UDPProtocolFactory ..> UDPPort : cria
    Cliente --> ProtocolFactory : recebe
```

### 6.3 Singleton (criacional)

- **Contexto:** `Logger`; cada função faz `new Logger()`.
- **Problema:** todos devem usar a **mesma instância**; com log em arquivo, cada novo `Logger` **apagaria o arquivo** dos anteriores.
- **Solução:** **construtor privado** (`new Logger()` fora da classe não compila), **atributo estático** com a instância única e método **público e estático** `getInstance()`, que a cria na primeira chamada.
- **Críticas** (o padrão **mais polêmico** do GoF): (1) pode **camuflar variáveis globais**, acessíveis via `Logger.getInstance()` em qualquer ponto, isto é, **acoplamento ruim**; (2) **dificulta testes**: o resultado pode depender de **estado global** (ex.: `m` retorna `x + y`, `x` parâmetro e `y` atributo de um Singleton).
- **Quando usar:** recurso que **conceitualmente** tem no máximo uma instância (o arquivo de log); abuso é usá-lo para criar globais. **Princípio:** reflete uma restrição do domínio; é o padrão que mais facilmente fere o baixo acoplamento.

```mermaid
classDiagram
    class Logger {
        -Logger instance$
        -Logger()
        +getInstance() Logger$
        +println(String msg) void
    }
    Cliente ..> Logger : getInstance
```

### 6.4 Proxy (estrutural)

- **Contexto:** `BookSearch` com `Book getBook(String ISBN)`.
- **Problema:** incluir **cache** sem colocá-lo em `BookSearch`: manter a classe **coesa** (SRP), o cache será feito por **outro desenvolvedor** com uma **biblioteca de terceiros**; separar o requisito **funcional** (pesquisar por ISBN) do **não-funcional** (cache).
- **Solução:** inserir um **objeto intermediário** entre o objeto base e seus clientes. Os clientes referenciam o proxy; o proxy referencia o base e **implementa as mesmas interfaces** (`BookSearchInterface`). Objetivo: **mediar o acesso**, agregando funcionalidades **sem que o objeto base tome conhecimento**. No `main`, `View` passa a receber `new BookSearchProxy(bs)`.
- Outros usos: **comunicação remota** (proxies chamados **stubs**), **alocação de memória sob demanda** (imagem pesada carregada só quando necessária) e **controle de acesso** (autenticação, permissões).
- **Quando usar:** controlar ou intermediar o acesso a um objeto sem alterar sua classe. **Princípios:** SRP, Prefira Interfaces a Classes, Aberto/Fechado.

```mermaid
classDiagram
    class BookSearchInterface {
        <<interface>>
        +getBook(String ISBN) Book
    }
    class BookSearch {
        +getBook(String ISBN) Book
    }
    class BookSearchProxy {
        -BookSearchInterface base
        +getBook(String ISBN) Book
    }
    BookSearchInterface <|.. BookSearch
    BookSearchInterface <|.. BookSearchProxy
    BookSearchProxy --> BookSearchInterface : base
    View --> BookSearchInterface : usa
```

### 6.5 Adaptador (estrutural)

- **Contexto:** controle de projetores com classes prontas dos fabricantes: `ProjetorSamsung.turnOn()` e `ProjetorLG.enable(int timer)` (minutos; `0` liga na hora).
- **Problema:** o sistema quer a interface única `Projetor { void liga(); }`, usada por `SistemaControleProjetores.init(Projetor)`, mas **não há acesso ao código** dos fabricantes.
- **Solução:** **Adaptador** (ou **Wrapper**) **converte a interface de uma classe para outra, esperada pelos clientes**. `AdaptadorProjetorSamsung implements Projetor`, guarda um `ProjetorSamsung` e, em `liga()`, chama `turnOn()`. Um adaptador **por classe adaptada**.
- **Quando usar:** integrar classes de terceiros/legado com interface incompatível e que não podem ser alteradas. **Princípios:** DIP (o sistema só conhece `Projetor`), Aberto/Fechado (novo fabricante = novo adaptador), composição.

```mermaid
classDiagram
    class Projetor {
        <<interface>>
        +liga() void
    }
    class SistemaControleProjetores {
        +init(Projetor projetor) void
    }
    class AdaptadorProjetorSamsung {
        -ProjetorSamsung projetor
        +liga() void
    }
    class AdaptadorProjetorLG {
        -ProjetorLG projetor
        +liga() void
    }
    class ProjetorSamsung {
        +turnOn() void
    }
    class ProjetorLG {
        +enable(int timer) void
    }
    SistemaControleProjetores --> Projetor : usa
    Projetor <|.. AdaptadorProjetorSamsung
    Projetor <|.. AdaptadorProjetorLG
    AdaptadorProjetorSamsung --> ProjetorSamsung : delega
    AdaptadorProjetorLG --> ProjetorLG : delega
```

### 6.6 Fachada (estrutural)

- **Contexto:** interpretador de uma linguagem X chamado de Java: o cliente faz `new Scanner("prog1.x")`, `new Parser(s)`, `p.parse()`, `new CodeGenerator(ast)` e `code.eval()`.
- **Problema:** o uso exige **conhecer classes internas** do interpretador; usuários pedem uma interface mais simples.
- **Solução:** **Fachada** é uma classe que **oferece uma interface mais simples para um sistema**, encapsulando as classes internas. `InterpretadorX(arq).eval()` executa os passos; uso em uma linha: `new InterpretadorX("prog1.x").eval();` (antes: três objetos internos e dois métodos).
- **Quando usar:** subsistema com muitas classes e passos, que clientes querem usar por um ponto de entrada simples. **Princípios:** ocultamento de informação e baixo acoplamento (aproxima-se de Demeter).

```mermaid
classDiagram
    class InterpretadorX {
        -String arq
        +InterpretadorX(String arq)
        +eval() void
    }
    class Parser {
        +parse() AST
    }
    class CodeGenerator {
        +eval() void
    }
    Cliente --> InterpretadorX : usa
    InterpretadorX ..> Scanner
    InterpretadorX ..> Parser
    InterpretadorX ..> CodeGenerator
    Parser --> Scanner
    CodeGenerator --> AST
```

### 6.7 Decorador (estrutural)

- **Contexto:** `TCPChannel` e `UDPChannel` implementam `Channel { void send(String msg); String receive(); }`.
- **Problema:** clientes querem **funcionalidades opcionais** (buffer, compactação, log) em qualquer combinação. Por **herança**: `TCPZipChannel`, `TCPBufferedZipChannel extends TCPZipChannel extends TCPChannel`, `UDPLogBufferedZipChannel`..., uma **explosão combinatória** de classes.
- **Solução:** alternativa à herança que usa **composição** para adicionar funcionalidades **dinamicamente** (aplicação de **Prefira Composição a Herança**). Configuração na instanciação por **`new` aninhados**: o mais interno cria a classe base; os externos a **decoram**: `new BufferChannel(new ZipChannel(new TCPChannel()))`.
- Peça central: `ChannelDecorator` (1) **é um `Channel`** e (2) **possui um `Channel`** para o qual **delega**. Decoradores reais (`ZipChannel`, `BufferChannel`) a estendem, fazem sua parte e repassam. Em `new ZipChannel(new TCPChannel()).send(m)`: `ZipChannel.send` compacta → `super.send` (`ChannelDecorator.send`) → `TCPChannel.send` transmite.
- **Quando usar:** responsabilidades opcionais e combináveis escolhidas pelo cliente. **Princípios:** composição > herança, Aberto/Fechado, SRP (uma funcionalidade por decorador).

```java
class ChannelDecorator implements Channel {
  private Channel channel;

  public ChannelDecorator(Channel channel) {
    this.channel = channel;
  }

  public void send(String msg) {
    channel.send(msg);
  }

  public String receive() {
    return channel.receive();
  }
}

class ZipChannel extends ChannelDecorator {
  public ZipChannel(Channel c) {
    super(c);
  }

  public void send(String msg) {
    super.send(compacta(msg));
  }

  public String receive() {
    return descompacta(super.receive());
  }
}
```

```mermaid
classDiagram
    class Channel {
        <<interface>>
        +send(String msg) void
        +receive() String
    }
    class ChannelDecorator {
        -Channel channel
        +send(String msg) void
        +receive() String
    }
    Channel <|.. TCPChannel
    Channel <|.. UDPChannel
    Channel <|.. ChannelDecorator
    ChannelDecorator o-- Channel : decora
    ChannelDecorator <|-- ZipChannel
    ChannelDecorator <|-- BufferChannel
    ChannelDecorator <|-- LogChannel
```

### 6.8 Strategy (comportamental)

- **Contexto:** `MyList` cujo `sort()` usa sempre **Quicksort**.
- **Problema:** clientes querem **escolher o algoritmo de ordenação**; `MyList` **não segue o Aberto/Fechado** quanto ao algoritmo.
- **Solução:** **parametrizar os algoritmos usados por uma classe**, **encapsulando uma família de algoritmos e tornando-os intercambiáveis**. O algoritmo vira atributo `SortStrategy strategy` (padrão `QuickSortStrategy`), com `setSortStrategy(...)`, e `sort()` delega: `strategy.sort(this)` (o algoritmo precisa acessar a lista). Estratégias: `SortStrategy` (abstrata), `QuickSortStrategy`, `ShellSortStrategy`.
- **Quando usar:** vários algoritmos para a mesma tarefa, sem querer antecipar a decisão no corpo da classe. **Princípios:** Aberto/Fechado, composição, DIP. Custo: uma classe abstrata e uma por algoritmo.

```mermaid
classDiagram
    class MyList {
        -SortStrategy strategy
        +setSortStrategy(SortStrategy strategy) void
        +sort() void
    }
    class SortStrategy {
        <<abstract>>
        +sort(MyList list) void*
    }
    class QuickSortStrategy {
        +sort(MyList list) void
    }
    class ShellSortStrategy {
        +sort(MyList list) void
    }
    MyList o-- SortStrategy : strategy
    SortStrategy <|-- QuickSortStrategy
    SortStrategy <|-- ShellSortStrategy
```

### 6.9 Observador (comportamental)

- **Contexto:** estação meteorológica: `Temperatura` (**modelo**) e `Termometro` (**visual**), que deve ser atualizado quando a temperatura muda.
- **Problema:** não acoplar modelo a interface, pois **interfaces mudam com frequência** (console hoje; Web, celular, termômetro digital ou analógico amanhã); reusar a notificação em outros pares (`PressaoAtmosferica`/`Barometro`, `UmidadeDoAr`/`Higrometro`, `VelocidadeDoVento`/`Anemometro`).
- **Solução:** relação **um-para-muitos** entre **sujeito** e **observadores**: quando o sujeito muda, eles são notificados. `Temperatura extends Subject` herda `addObserver` e `notifyObservers` (chamado em `setTemp`), que chama `update` de cada observador; observadores implementam `Observer.update(Subject s)` (ex.: `TermometroCelsius` faz `((Temperatura) s).getTemp()`).
- **Vantagens:** (1) **sujeitos não conhecem seus observadores**, apenas publicam um evento, o que facilita reusar o sujeito e criar vários observadores; (2) `Subject`/`Observer` são **reusáveis** por outros pares.
- **Quando usar:** mudança em um objeto deve atualizar um número variável de outros, sem conhecê-los (modelo × visão). **Princípios:** baixo acoplamento, DIP, Aberto/Fechado, separação apresentação × negócio. Base do publish/subscribe (cap. 7).

```mermaid
classDiagram
    class Subject {
        -List~Observer~ observers
        +addObserver(Observer observer) void
        +notifyObservers() void
    }
    class Observer {
        <<interface>>
        +update(Subject s) void
    }
    class Temperatura {
        -double temp
        +getTemp() double
        +setTemp(double temp) void
    }
    class TermometroCelsius {
        +update(Subject s) void
    }
    class TermometroFahrenheit {
        +update(Subject s) void
    }
    Subject <|-- Temperatura
    Subject "1" o-- "*" Observer : notifica
    Observer <|.. TermometroCelsius
    Observer <|.. TermometroFahrenheit
```

### 6.10 Template Method (comportamental)

- **Contexto:** folha de pagamento com `Funcionario`, `FuncionarioPublico` e `FuncionarioCLT`.
- **Problema:** padronizar na classe base um **modelo** do cálculo de salário; as subclasses só adaptam as **particularidades** e sabem exatamente quais métodos implementar.
- **Solução:** o **esqueleto de um algoritmo** fica numa classe abstrata, com **passos pendentes** (abstratos) implementados nas subclasses, que customizam o algoritmo **sem mudar sua estrutura**. `calcSalarioLiquido()` (template) retorna `salario - prev - saude - outros`, chamando os abstratos `calcDescontosPrevidencia()`, `calcDescontosPlanoSaude()` e `calcOutrosDescontos()`.
- **Inversão de controle:** **código antigo chama código novo** (`Funcionario` chama métodos das subclasses, escritas depois); fundamental para **frameworks** (aplicações semiprontas customizadas pelos clientes).
- **Quando usar:** variantes com a **mesma sequência de passos**, diferindo em alguns. **Princípios:** Aberto/Fechado por **herança**; subclasses devem respeitar Liskov.

```mermaid
classDiagram
    class Funcionario {
        <<abstract>>
        #double salario
        +calcSalarioLiquido() double
        #calcDescontosPrevidencia() double*
        #calcDescontosPlanoSaude() double*
        #calcOutrosDescontos() double*
    }
    class FuncionarioPublico {
        #calcDescontosPrevidencia() double
        #calcDescontosPlanoSaude() double
        #calcOutrosDescontos() double
    }
    class FuncionarioCLT {
        #calcDescontosPrevidencia() double
        #calcDescontosPlanoSaude() double
        #calcOutrosDescontos() double
    }
    Funcionario <|-- FuncionarioPublico
    Funcionario <|-- FuncionarioCLT
```

### 6.11 Visitor (comportamental)

- **Contexto:** estacionamento com `Veiculo` e subclasses `Carro`, `Onibus`, `Motocicleta` numa lista, uma **estrutura de dados polimórfica**.
- **Problema:** executar **operações em todos os veículos** (imprimir, persistir, avisar donos) **fora das classes de `Veiculo`**, em um `PrintVisitor` com `visit(Carro)`, `visit(Onibus)`, `visit(Motocicleta)`. Mas `visitor.visit(veiculo)` **não compila**: Java, C++ e C# escolhem o método só pelo tipo do **alvo** (*single dispatch*) e o compilador só conhece o tipo estático `Veiculo` ("Veiculo cannot be converted to Carro"). Seria preciso **despacho duplo** (*double dispatch*, ex.: Common Lisp). Como simulá-lo em Java?
- **Solução:** **adicionar uma operação a uma família de objetos sem modificar suas classes**. Cada classe ganha `accept(Visitor v)` (abstrato na raiz), implementado como `v.visit(this)`: dentro de `Carro`, `this` é `Carro`, e o compilador escolhe `visit(Carro)`; o resto depende só do tipo dinâmico de `v` (single dispatch). O laço vira `veiculo.accept(visitor)`.
- **Vantagens:** facilita **adicionar métodos a uma hierarquia**; cada visitor agrupa operações relacionadas. **Desvantagens:** nova classe (`Caminhao`) exige `visit(Caminhao)` em **todos os visitors**; pode **quebrar o encapsulamento** (getters públicos para os visitors).
- **Quando usar:** hierarquia **estável** com **novas operações** frequentes. **Princípios:** Aberto/Fechado para operações (não para tipos), SRP; tensão com ocultamento.

```java
abstract class Veiculo {
  abstract public void accept(Visitor v);
}

class Carro extends Veiculo {
  public void accept(Visitor v) {
    v.visit(this);
  }
}

PrintVisitor visitor = new PrintVisitor();
for (Veiculo veiculo : listaDeVeiculosEstacionados) {
  veiculo.accept(visitor);
}
```

```mermaid
classDiagram
    class Visitor {
        <<interface>>
        +visit(Carro c) void
        +visit(Onibus o) void
        +visit(Motocicleta m) void
    }
    class PrintVisitor {
        +visit(Carro c) void
        +visit(Onibus o) void
        +visit(Motocicleta m) void
    }
    class Veiculo {
        <<abstract>>
        +accept(Visitor v) void*
    }
    class Carro {
        +accept(Visitor v) void
    }
    class Onibus {
        +accept(Visitor v) void
    }
    class Motocicleta {
        +accept(Visitor v) void
    }
    Visitor <|.. PrintVisitor
    Visitor <|.. PersistVisitor
    Veiculo <|-- Carro
    Veiculo <|-- Onibus
    Veiculo <|-- Motocicleta
    Veiculo ..> Visitor : accept chama visit
```

### 6.12 Outros Padrões de Projeto

- **Iterador** (comportamental): interface padronizada para **caminhar sobre uma estrutura de dados** (`hasNext()`, `next()`), **sem conhecer seu tipo concreto**; permite **vários caminhamentos simultâneos**. Liga-se a ocultamento e DIP.

```mermaid
classDiagram
    class Iterable {
        <<interface>>
        +iterator() Iterator
    }
    class Iterator {
        <<interface>>
        +hasNext() boolean
        +next() Object
    }
    Iterable <|.. ArrayList
    Iterator <|.. ArrayListIterator
    ArrayList ..> ArrayListIterator : cria
    Cliente --> Iterable : usa
    Cliente --> Iterator : percorre
```

- **Builder** (criacional): instancia objetos com **muitos atributos, alguns opcionais** (com *default*): `new Livro.Builder().setNome("Engenharia Soft Moderna").setEditora("UFMG").setAno(2020).build()`. Evita (1) **vários construtores**, com confusão sobre a **ordem** dos parâmetros, e (2) **setters em `Livro`**, que **quebrariam o ocultamento** (atributos alteráveis a qualquer momento); com o Builder, os atributos só são definidos **na instanciação**. Versão de **Joshua Bloch** (não a do GoF), hoje a mais comum (ex.: `Calendar.Builder`); `Livro.Builder` é classe **interna, pública e estática**.

```mermaid
classDiagram
    class Livro {
        -String nome
        -String editora
        -int ano
        -Livro(LivroBuilder b)
    }
    class LivroBuilder {
        +setNome(String nome) LivroBuilder
        +setEditora(String editora) LivroBuilder
        +setAno(int ano) LivroBuilder
        +build() Livro
    }
    LivroBuilder ..> Livro : build cria
```

No diagrama, `LivroBuilder` representa a classe interna `Livro.Builder`.

### 6.13 Quando Não Usar Padrões de Projeto?

- Padrões dão flexibilidade, mas **têm custo**: Fábrica exige ao menos **mais uma classe**; Strategy, **uma classe abstrata e uma por algoritmo**.
- Perguntar antes: **Fábrica**: vamos mesmo criar objetos de tipos diferentes? Se não, use `new`. **Strategy**: haverá usuários que precisarão de algoritmos alternativos? Se não, implemente o algoritmo na classe.
- **Paternite**: "inflamação" associada ao **uso precipitado** de padrões, com ganhos de flexibilidade questionáveis.
- **Ousterhout**: o maior risco é a **super-aplicação**; padrões só melhoram o projeto quando o uso é **justificado**. Exemplo: abrir arquivo em Java empilhando `FileInputStream` → `BufferedInputStream` → `ObjectInputStream`; como quase sempre se quer buffer, ele deveria ser **default** e as duas primeiras classes poderiam ser **fundidas**.

## Padrões que se confundem

| Padrões | Em comum | Como distinguir |
|---------|----------|-----------------|
| **Proxy × Decorador** | Mesma interface do objeto base, referência a ele e delegação | **Proxy** **controla o acesso** ou agrega requisito **não-funcional** (cache, segurança, remoto). **Decorador** agrega **funcionalidades opcionais** que o **cliente combina** na criação, evitando explosão de subclasses |
| **Proxy × Adaptador** | Ficam entre cliente e objeto e delegam | Proxy mantém a **mesma interface**; Adaptador **converte** em **outra** (`liga()` → `turnOn()`) |
| **Decorador × Adaptador** | Ambos são *wrappers* | Decorador mantém a interface e **acrescenta comportamento**; Adaptador **muda a interface** |
| **Fachada × Adaptador** | Oferecem ao cliente uma interface diferente | Adaptador: **uma** classe, para uma interface **já esperada** (compatibilidade). Fachada: **subsistema inteiro** atrás de interface **nova e simples** (complexidade de uso) |
| **Strategy × Template Method** | Tornam variável parte de um algoritmo (OCP) | Strategy: **composição**, o algoritmo **inteiro** é um objeto trocável em execução. Template Method: **herança**, **esqueleto fixo** na superclasse e **alguns passos** nas subclasses |
| **Fábrica × Fábrica Abstrata** | Escondem `new` atrás de interfaces | Método fábrica: **um tipo**. Fábrica Abstrata: **família** de objetos relacionados |
| **Visitor × Strategy** | Tiram comportamento da classe | Visitor: **novas operações** sobre **uma hierarquia**. Strategy: **algoritmos alternativos** de **uma** tarefa |

Ligação com o cap. 5: **Aberto/Fechado** → Fábrica, Fábrica Abstrata, Strategy, Template Method, Decorador, Observador, Visitor; **Composição > Herança** → Decorador (exemplo central), Strategy, Proxy, Adaptador; **DIP** → Fábrica, Proxy, Adaptador, Observador, Iterador; **SRP** → Proxy, Decorador, Strategy, Visitor; **Ocultamento** → Fachada, Iterador, Builder.

## Como reconhecer o padrão no enunciado

Roteiro de resposta: (1) nomear o padrão e a categoria; (2) apontar o problema no enunciado; (3) listar classes, interfaces e métodos com seu papel; (4) desenhar o diagrama; (5) citar o princípio atendido; (6) citar um custo.

| Gatilho no enunciado | Padrão |
|----------------------|--------|
| tipo do objeto criado depende de configuração; "não espalhar `new`" | Fábrica |
| famílias de objetos que devem ser compatíveis entre si | Fábrica Abstrata |
| instância única; recurso único (log) | Singleton |
| cache, autenticação, acesso remoto, carga sob demanda sem alterar a classe | Proxy |
| classes de fornecedores/legado com interfaces diferentes que não podem ser alteradas | Adaptador |
| subsistema complexo; cliente conhece classes demais; um ponto de entrada | Fachada |
| funcionalidades opcionais em qualquer combinação; explosão de subclasses | Decorador |
| vários algoritmos/regras para a mesma tarefa; trocar em execução | Strategy |
| quando X mudar, várias telas/objetos devem ser atualizados | Observador |
| mesma sequência de passos, detalhes mudam por tipo; novo tipo com a mesma estrutura | Template Method |
| nova operação sobre todos os elementos de uma hierarquia estável | Visitor |
| percorrer coleção sem conhecer a implementação | Iterador |
| muitos atributos opcionais; muitos construtores | Builder |

**Cenário: Paciência que passa a ter Freecell.** Os jogos compartilham a estrutura da partida (embaralhar, distribuir, jogadas validadas, verificar vitória) e diferem nas regras. Padrão: **Template Method**: `JogoDeCartas.jogar()` é o template; `distribuirCartas()`, `movimentoValido(Movimento)` e `venceu()` são passos abstratos implementados por `Paciencia` e `Freecell`. Novo jogo = nova subclasse (OCP). Alternativa: **Strategy** (`Jogo` com atributo `RegrasDoJogo`), se as regras precisarem ser trocadas em execução.

```mermaid
classDiagram
    class JogoDeCartas {
        <<abstract>>
        #Baralho baralho
        +jogar() void
        #embaralhar() void
        #distribuirCartas() void*
        #movimentoValido(Movimento m) boolean*
        #venceu() boolean*
    }
    class Paciencia {
        #distribuirCartas() void
        #movimentoValido(Movimento m) boolean
        #venceu() boolean
    }
    class Freecell {
        #distribuirCartas() void
        #movimentoValido(Movimento m) boolean
        #venceu() boolean
    }
    JogoDeCartas <|-- Paciencia
    JogoDeCartas <|-- Freecell
```

**Cenário: agência de viagens com muitos serviços de interfaces diferentes.** Cada fornecedor (aérea, hotel, locadora) tem sua API, e o cliente quer reservar um pacote numa operação. **Adaptador** unifica cada fornecedor sob interfaces da agência (`ServicoVoo`, `ServicoHotel`, `ServicoCarro`); **Fachada** (`AgenciaFacade.reservarPacote`) esconde a orquestração. Novo fornecedor = novo adaptador (OCP); a fachada depende só das interfaces (DIP). Se o problema for só a complexidade, basta a Fachada; se for só a incompatibilidade, basta o Adaptador.

```mermaid
classDiagram
    class AgenciaFacade {
        +reservarPacote(Pedido p) Reserva
        +cancelarPacote(Reserva r) void
    }
    class ServicoVoo {
        <<interface>>
        +reservar(Pedido p) Bilhete
    }
    class ServicoHotel {
        <<interface>>
        +reservar(Pedido p) Hospedagem
    }
    class AdaptadorCiaAerea {
        -ApiCiaAerea api
        +reservar(Pedido p) Bilhete
    }
    class AdaptadorRedeHotel {
        -ApiRedeHotel api
        +reservar(Pedido p) Hospedagem
    }
    class ApiCiaAerea {
        +reservarAssento(String voo, String cpf) String
    }
    class ApiRedeHotel {
        +bookRoom(String hotel, Date entrada, Date saida) int
    }
    Cliente --> AgenciaFacade : usa
    AgenciaFacade --> ServicoVoo
    AgenciaFacade --> ServicoHotel
    ServicoVoo <|.. AdaptadorCiaAerea
    ServicoHotel <|.. AdaptadorRedeHotel
    AdaptadorCiaAerea --> ApiCiaAerea : delega
    AdaptadorRedeHotel --> ApiRedeHotel : delega
```

## Conceitos e termos em destaque

| Termo | Definição resumida | Seção |
|-------|--------------------|-------|
| Padrão de projeto; contexto, problema, solução | Solução testada para problema recorrente de projeto | 6.1 |
| Christopher Alexander; Gang of Four | Origem (arquitetura civil, 1977); catálogo de 23 padrões (1995) | 6.1 |
| Design for change | Projetar considerando mudanças inevitáveis | 6.1 |
| Criacionais / estruturais / comportamentais | Criação / composição / interação e responsabilidades | 6.1 |
| Método fábrica estático; "aspirador de `new`" | Cria objetos ocultos atrás de interface (Bloch) | 6.2 |
| Fábrica Abstrata | Vários métodos fábrica para uma família de objetos | 6.2 |
| Singleton | No máximo uma instância; risco de global disfarçada e testes difíceis | 6.3 |
| Proxy; objeto base; stub | Intermediário com a mesma interface; stub = proxy remoto | 6.4 |
| Adaptador (Wrapper) | Converte uma interface na esperada pelos clientes | 6.5 |
| Fachada | Interface mais simples para um sistema | 6.6 |
| Decorador; explosão combinatória | Funcionalidades opcionais por composição e `new` aninhados | 6.7 |
| Strategy | Família de algoritmos intercambiáveis | 6.8 |
| Observador; sujeito; um-para-muitos | Sujeito notifica observadores (`addObserver`, `notifyObservers`, `update`) | 6.9 |
| Template Method; inversão de controle | Esqueleto na superclasse; código antigo chama código novo; frameworks | 6.10 |
| Single × double dispatch; `accept`/`visit` | Escolha pelo alvo / pelo alvo e parâmetro; Visitor simula o duplo | 6.11 |
| Iterador; Builder | Percurso padronizado; instanciação com atributos opcionais | 6.12 |
| Paternite; super-aplicação | Uso precipitado e exagerado de padrões | 6.13 |
| Null Object | Objeto neutro no lugar de `null` | Ex. 12 |

## Citações para guardar

- Gang of Four: "A design that doesn't take change into account risks major redesign in the future." (epígrafe)
- Alexander: "Cada padrão descreve um problema que sempre ocorre em nosso contexto e uma solução para ele, de forma que possamos usá-la um milhão de vezes." (6.1)
- Gamma et al.: "Padrões de projeto descrevem objetos e classes que se relacionam para resolver um problema de projeto genérico em um contexto particular." (6.1)
- "Singleton deve ser usado para modelar recursos que, conceitualmente, devem possuir no máximo uma instância durante a execução de um programa." (6.3)
- "Métodos template permitem que código antigo chame código novo." (6.10)
- Ousterhout: "O maior risco de padrões de projetos é a sua super-aplicação (over-application)." (6.13)

## Exercícios de fixação

| Q | Seção | Resposta resumida |
|---|-------|-------------------|
| 1 | 6.1, 6.3, 6.10, 6.12 | **(F)** Prototype é **criacional**. **(F)** Singleton garante **no máximo** uma instância (não "ao menos uma"). **(V)** Template Method define o esqueleto e posterga passos para subclasses. **(V)** Iterator acessa os elementos sem expor a representação. |
| 2 | 6.2-6.12 | Interface unificada de alto nível → **Fachada**; no máximo uma instância → **Singleton**; objetos com atributos opcionais → **Builder**; converte interface → **Adaptador**; família de objetos → **Fábrica Abstrata**; centraliza criação de um tipo → **Fábrica (método fábrica)**; intermediário que controla acesso → **Proxy**; adiciona funcionalidades dinamicamente → **Decorador**; caminhar em estruturas → **Iterador**; parametriza algoritmos → **Strategy**; adiciona função a elementos sem alterá-los → **Visitor**; avisa que o estado mudou → **Observador**; esqueleto com passos nas subclasses → **Template Method**. |
| 3 | 6.1 | Fábrica (método fábrica), Fábrica Abstrata, Singleton e Builder. |
| 4 | 6.2-6.12; cap. 5 | **Aberto/Fechado**: Fábrica, Fábrica Abstrata, Decorador, Strategy, Observador, Template Method, Visitor. **Desacoplam**: Observador (modelo × interface), Fábrica (cliente × classe concreta), Adaptador (sistema × classe do fabricante), Fachada (cliente × classes internas), Strategy (classe × algoritmo). **Coesão**: Proxy (cache fora de `BookSearch`), Decorador, Strategy, Visitor, Observador. **Simplificam o uso**: Fachada (e Builder, na instanciação). |
| 5 | 6.4, 6.7, 6.11 | **Semelhança**: acrescentam comportamento a classes **sem alterar seu código** (Proxy e Decorador têm ainda a mesma estrutura: mesma interface + referência + delegação). **Diferença**: Proxy controla o acesso a **um objeto** (requisito não-funcional); Decorador empilha **funcionalidades opcionais** escolhidas na criação; Visitor adiciona **operações** a **uma hierarquia**, despachadas por `accept`/`visit`. |
| 6 | 6.5 | `liga()` chama `projetor.enable(0)` (0 = liga na hora). Código abaixo. |
| 7 | 6.7 | **Herança**: uma subclasse por combinação não vazia (ordem irrelevante): 4+6+4+1 = **2⁴ − 1 = 15**. **Decoradores**: **5** classes (4 concretos + 1 decorador base, como `ChannelDecorator`); combinações montadas com `new` aninhados. Exponencial × linear (n + 1). |
| 8 | 6.7 | `LogChannel extends ChannelDecorator`, imprime e delega a `super`. Código abaixo. |
| 9 | 6.9 | Percorrer `observers` chamando `update(this)`. Código abaixo. |
| 10 | 6.13 | Buffer ligado por **default** com forma **explícita** de desligar: parâmetro no construtor (`new ArquivoEntrada("dados.txt", false)`) ou método `desativarBuffer()`. O caso comum fica simples e o raro, possível. |
| 11 | 6.11; cap. 4 | Linhas de vida `main`, `visitor: PrintVisitor`, `umCarro: Carro`, `umOnibus: Onibus`, `umOutroCarro: Carro`. (1) `main` cria `visitor`; (2) `main → umCarro: accept(visitor)` → aninhado `umCarro → visitor: visit(umCarro)` [`visit(Carro)`]; (3) `main → umOnibus: accept(visitor)` → `visit(umOnibus)` [`visit(Onibus)`]; (4) `main → umOutroCarro: accept(visitor)` → `visit(umOutroCarro)` [`visit(Carro)`]. Cada `visit` termina antes do próximo `accept`. |
| 12 | além do texto | **Null Object**: em vez de `null`, retorna-se um objeto da mesma interface com **comportamento neutro** (ex.: `NullLogger` com `log` vazio). Elimina `if (obj != null)` espalhados, reduz `NullPointerException` e trata a ausência por **polimorfismo**. Ver *Introduce Null Object* (Fowler) e Martin & Martin, cap. 25. |

### Q6 - AdaptadorProjetorLG

```java
class AdaptadorProjetorLG implements Projetor {
  private ProjetorLG projetor;

  AdaptadorProjetorLG(ProjetorLG projetor) {
    this.projetor = projetor;
  }

  public void liga() {
    projetor.enable(0);
  }
}
```

### Q8 - LogChannel

```java
class LogChannel extends ChannelDecorator {
  public LogChannel(Channel c) {
    super(c);
  }

  public void send(String msg) {
    System.out.println("Enviando: " + msg);
    super.send(msg);
  }

  public String receive() {
    String msg = super.receive();
    System.out.println("Recebido: " + msg);
    return msg;
  }
}
```

### Q9 - notifyObservers

```java
public void notifyObservers() {
  for (Observer observer : observers) {
    observer.update(this);
  }
}
```

## Referências

- GAMMA, Erich; HELM, Richard; JOHNSON, Ralph; VLISSIDES, John. *Design Patterns: Elements of Reusable Object-Oriented Software*. Addison-Wesley, 1995.
- BLOCH, Joshua. *Effective Java*. 3. ed. Prentice Hall, 2017.
- FREEMAN, Eric et al. *Head First Design Patterns*. O'Reilly, 2004.
- GUERRA, Eduardo. *Design Patterns com Java: Projeto Orientado a Objetos guiado por Padrões*. Casa do Código, 2014.
- OUSTERHOUT, John. *A Philosophy of Software Design*. 2018.
- MARTIN, Robert C.; MARTIN, Micah. *Agile Principles, Patterns, and Practices in C#* (cap. 25, Null Object).
- FOWLER, Martin. *Refactoring* (refactoring *Introduce Null Object*).
