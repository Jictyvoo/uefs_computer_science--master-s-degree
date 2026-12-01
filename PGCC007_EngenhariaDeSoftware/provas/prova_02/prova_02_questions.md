# Segunda Avaliação

**PGCC007 - Engenharia de Software (2026.2)**
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

> [!info] Regras
> A avaliação é formada por 7 questões dissertativas e deve ser respondida sem nenhum tipo de consulta.
>
> As duas primeiras questões (Questões 01 e 02) são sobre padrões de projeto. Você pode escolher uma das duas para responder. O valor é 2,0 pontos. Se você responder as duas, vai receber um ponto extra, até o limite de 10,0 pontos, que é a pontuação máxima da prova. O ponto extra só vale se você acertar as duas questões. Em anexo são apresentadas as formas canônicas dos padrões vistos no curso apenas para facilitar a explicação das respostas quando você identificar os padrões. Você não precisa utilizar o anexo, caso ache que não ajuda.
>
> As questões 03 e 04 são sobre teste de software. A Questão 03 vale 0,5 ponto e a Questão 04 vale 1,5 ponto. As demais questões valem 2,0 pontos.

---

## Questão 01 (2,0)

O modelo abaixo é um recorte de um sistema representando um jogo de cartas Paciência. A classe `Cliente` tem uma referência para a classe `Paciencia`. O `Cliente` então pode realizar chamadas ao método `mova(carta, posicaoOrigem, posicaoDestino)` da classe `Paciencia`. Desconsidere os tipos dos argumentos do método. Este método representa a implementação das regras do jogo de Paciência. Ele decide se a solicitação do cliente de mover uma carta da posição origem para a posição destino pode ou não ser realizada. Essa decisão depende das cores, numeração das cartas e pilhas do jogo (descarte, fileiras, fundações, etc.).

O sistema evoluiu. Agora ele implementará o jogo **Freecell**. Neste caso, as regras para mover cartas mudam: a relação entre cores, numeração e pilhas do Freecell é diferente do Paciência. Discuta o impacto dessa modificação no sistema. Apresente a sua solução: modelo com seus principais métodos e uma explicação dos mesmos (modelo e métodos). Ou seja, explique como seu sistema funcionará, destacando os ganhos do ponto de vista da manutenibilidade. Atenha-se à parte do jogo que está representada no modelo. Se adotou um padrão, use-o para explicar sua solução.

```mermaid
classDiagram
    direction LR
    class Cliente
    class Paciencia {
        +boolean mova(carta, posicaoOrigem, posicaoDestino)
    }
    Cliente o-- Paciencia
```

---

## Questão 02 (2,0)

Considere uma agência de viagens. Originalmente, o sistema dessa agência de viagens tratava de reservas de hotéis. Ele é representado pelo código abaixo. A empresa cresceu e os requisitos mudaram: agora a agência propõe reservas conjuntas de hotéis e compra de passagens aéreas. Ou seja, o cliente também pode comprar passagens aéreas para determinadas datas. O `Cliente` é a classe que representa os usuários do sistema. E os requisitos continuam mudando: você poderá comprar ingressos para shows, alugar carros, contratar serviços de *pet shop*, marcar encontros em sites de relacionamentos, e uma série de outros serviços que a agência pode oferecer. Cada novo serviço é implementado a partir de sua própria estrutura, ou seja, cada novo tipo de serviço tem um conjunto diferente de classes e métodos públicos variados para resolver as demandas que cada tipo de cliente vier a solicitar para o sistema. Por exemplo, alugar um carro é diferente de comprar um ingresso para show, ou de marcar um encontro. Assim, a implementação do cliente que desejar comprar um carro terá que conhecer um conjunto de classes e métodos diferentes do cliente que deseja marcar um encontro. Primeiro, você deve discutir o impacto dessas mudanças no sistema. Depois, deve discutir se é possível minimizar este impacto:

- **Se sim**, diga como. É possível usar um padrão de projeto? Se sim, diga qual e proponha a solução (represente as classes com seus métodos e explique como funciona sua solução). Se não há um padrão de projeto adequado, apenas apresente sua solução.
- **Se não**, discuta se a solução apresenta a implementação de algum padrão de projeto e qual é o padrão.

```java
import java.util.Date;

public class AgendadorHoteis {

    public String getHoteis(Date inicioPeriodo, Date fimPeriodo) {

        String listaHoteis = "Hoteis: ";

        // Implementacao nao apresentada. Considere que esta parte do codigo realiza
        // procedimento para agrupar hoteis no periodo e monta a variavel listaHoteis

        return listaHoteis;
    }
}
```

```java
import java.util.Date;

public class Cliente {

    public static void main(String[] args) {

        // Considere que, de alguma forma, as variaveis
        // inicioPeriodo e fimPeriodo sao preenchidas corretamente
        Date inicioPeriodo = new Date();
        Date fimPeriodo = new Date();

        AgendadorHoteis propostasReservas = new AgendadorHoteis();

        String agoraPossoEscolherOndeVou = propostasReservas
            .getHoteis(inicioPeriodo, fimPeriodo);

        // Cliente faz o que quer com a variavel "agoraPossoEscolherOndeVou"
    }
}
```

---

## Questão 03 (0,5)

Uma equipe está realizando testes com o código-fonte de um sistema. Os testes envolvem a verificação de diversos componentes individualmente, bem como das interfaces entre eles. Que tipo(s) de teste(s) esta equipe está realizando?

---

## Questão 04 (1,5)

Descreva três benefícios associados ao uso de testes de unidade.

---

## Questão 05 (2,0)

Apresente duas vantagens e duas desvantagens do uso de arquitetura de software baseada em microsserviços.

---

## Questão 06 (2,0)

Explique o conceito de refactoring, indique ao menos dois atributos de qualidade do software que são impactados com refactoring e descreva a relação de refactoring com testes de unidade.

---

## Questão 07 (2,0)

Descreva duas vantagens de um Sistema de Controle de Versões Distribuído (DVCS), como o git, quando comparado ao Sistema de Controle de Versões Centralizado, como o cvs ou svn (VCS).

```mermaid
flowchart TB
    subgraph VCS["VCS Centralizado: existe um único repositório, no nodo servidor"]
        direction TB
        S["Servidor"] --- R[("Repositório")]
        R -. update .-> C1["Cliente"]
        C1 -. commit .-> R
        R -. update .-> C2["Cliente"]
        C2 -. commit .-> R
    end
    subgraph DVCS["VCS Distribuído (DVCS): cada cliente possui um servidor"]
        direction TB
        CC["Cliente"] --- RC[("Repositório Central")]
        RC -. pull .-> RL1[("Repositório")]
        RL1 -. push .-> RC
        RC -. pull .-> RL2[("Repositório")]
        RL2 -. push .-> RC
        CL1["Cliente"] -- commit --> RL1
        CL2["Cliente"] -- commit --> RL2
    end
```

---

## Anexo: formas canônicas dos padrões de projeto vistos no curso

### Builder

```mermaid
classDiagram
    direction LR
    class Director {
        +Construct()
    }
    class Builder {
        <<interface>>
        +BuildPart()
    }
    class ConcreteBuilder {
        +BuildPart()
        +GetResult()
    }
    class Product
    Director o-- Builder
    Builder <|.. ConcreteBuilder
    ConcreteBuilder ..> Product
```

### Proxy

```mermaid
classDiagram
    class Client
    class Subject {
        Request()
    }
    class RealSubject {
        Request()
    }
    class Proxy {
        Request()
    }
    Client --> Subject
    Subject <|-- RealSubject
    Subject <|-- Proxy
    Proxy --> RealSubject : realSubject
    note for Proxy "realSubject->Request()"
```

### Iterator

```mermaid
classDiagram
    direction LR
    class Agregado {
        <<interface>>
        createIterator()
    }
    class Iterator {
        <<interface>>
        hasNext()
        next()
        remove()
    }
    class Cliente
    class AgregadoConcreto {
        createIterator()
    }
    class IteratorConcreto {
        hasNext()
        next()
        remove()
    }
    Cliente --> Agregado
    Cliente --> Iterator
    Agregado <|.. AgregadoConcreto
    Iterator <|.. IteratorConcreto
    AgregadoConcreto --> IteratorConcreto
```

### Decorator

```mermaid
classDiagram
    class Component {
        Operation()
    }
    class ConcreteComponent {
        Operation()
    }
    class Decorator {
        Operation()
    }
    class ConcreteDecoratorA {
        addedState
        Operation()
    }
    class ConcreteDecoratorB {
        Operation()
        AddedBehavior()
    }
    Component <|-- ConcreteComponent
    Component <|-- Decorator
    Decorator o-- "1" Component : component
    Decorator <|-- ConcreteDecoratorA
    Decorator <|-- ConcreteDecoratorB
    note for Decorator "component->Operation()"
    note for ConcreteDecoratorB "Decorator::Operation(); AddedBehavior()"
```

### Strategy

```mermaid
classDiagram
    class Context {
        ContextInterface()
    }
    class Strategy {
        AlgorithmInterface()
    }
    class ConcreteStrategyA {
        AlgorithmInterface()
    }
    class ConcreteStrategyB {
        AlgorithmInterface()
    }
    class ConcreteStrategyC {
        AlgorithmInterface()
    }
    Context o-- Strategy : strategy
    Strategy <|-- ConcreteStrategyA
    Strategy <|-- ConcreteStrategyB
    Strategy <|-- ConcreteStrategyC
```

### Adapter

```mermaid
classDiagram
    direction LR
    class Cliente
    class Alvo {
        +pedido() void
    }
    class Adapter {
        +pedido() void
    }
    class Adaptada {
        +pedidoEspecifico()
    }
    Cliente --> Alvo
    Alvo <|-- Adapter
    Adapter --> Adaptada
    note for Adapter "adaptada->pedidoEspecifico()"
```

### Facade

```mermaid
classDiagram
    class Facade
    namespace ClassesDoSubsistema {
        class ClasseA
        class ClasseB
        class ClasseC
        class ClasseD
        class ClasseE
        class ClasseF
    }
    Facade --> ClasseB
    Facade --> ClasseC
    Facade --> ClasseE
    ClasseA -- ClasseB
    ClasseB ..> ClasseC
    ClasseD <|-- ClasseE
    ClasseD <|-- ClasseF
```

### Abstract Factory

```mermaid
classDiagram
    class Cliente
    class ProdutoAbstratoA
    class ProdutoAbstratoB
    class ProdutoA1
    class ProdutoA2
    class ProdutoB1
    class ProdutoB2
    class AbstractFactory {
        +criarProdutoA() void
        +criarProdutoB() void
    }
    class FabricaConcretaA {
        +criarProdutoA() void
        +criarProdutoB() void
    }
    class FabricaConcretaB {
        +criarProdutoA() void
        +criarProdutoB() void
    }
    Cliente ..> ProdutoAbstratoA
    Cliente ..> ProdutoAbstratoB
    Cliente ..> AbstractFactory
    ProdutoAbstratoA <|-- ProdutoA1
    ProdutoAbstratoA <|-- ProdutoA2
    ProdutoAbstratoB <|-- ProdutoB1
    ProdutoAbstratoB <|-- ProdutoB2
    AbstractFactory <|-- FabricaConcretaA
    AbstractFactory <|-- FabricaConcretaB
    FabricaConcretaA ..> ProdutoA1
    FabricaConcretaA ..> ProdutoB1
    FabricaConcretaB ..> ProdutoA2
    FabricaConcretaB ..> ProdutoB2
```

### Template Method

```mermaid
classDiagram
    class ClasseAbstrata {
        <<abstract>>
        TemplateMethod()
        OperacaoPrimitiva1()*
        OperacaoPrimitiva2()*
    }
    class ClasseConcreta {
        OperacaoPrimitiva1()
        OperacaoPrimitiva2()
    }
    ClasseAbstrata <|-- ClasseConcreta
    note for ClasseAbstrata "TemplateMethod: ... OperacaoPrimitiva1() ... OperacaoPrimitiva2() ..."
```

### Observer

```mermaid
classDiagram
    direction LR
    class Sujeito {
        Anexar(in Observer)
        Desanexar(in Observer)
        Notificar()
    }
    class Observer {
        Atualizar()
    }
    class SujeitoConcreto {
        estadoSujeito
        ObterEstado()
        SalvarEstado()
    }
    class ObservadorConcreto {
        estadoObservador
        Atualizar()
    }
    Sujeito --> Observer : observadores
    Sujeito <|-- SujeitoConcreto
    Observer <|-- ObservadorConcreto
    ObservadorConcreto --> SujeitoConcreto : sujeito
    note for Sujeito "para todo o em observadores: o->Atualizar()"
    note for SujeitoConcreto "return estadoSujeito"
    note for ObservadorConcreto "estadoObservador = sujeito->ObterEstado()"
```

### Singleton

```mermaid
classDiagram
    class Singleton {
        -instance$
        -singletonData
        +getInstance()$
        +SingletonOperation()
        +getSingletonData()
    }
    note for Singleton "getInstance: return instance"
```
