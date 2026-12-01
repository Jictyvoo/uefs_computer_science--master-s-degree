# Segunda Avaliação - Respostas

**PGCC007 - Engenharia de Software (2026.2)**
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

> [!info] Como ler este arquivo
> Cada questão traz o enunciado seguido da resposta. Nas questões de padrões de projeto (01 e 02), a resposta segue o roteiro cobrado: impacto da mudança, padrão escolhido (com os papéis do anexo), modelo e código, funcionamento e ganhos de manutenibilidade. Responder as duas dá ponto extra, mas só se ambas estiverem corretas; a Questão 01 é a mais segura.
>
> Base teórica: VALENTE, *Engenharia de Software Moderna* (caps. 6 a 10), com os fichamentos em [`../../fichamentos/`](../../fichamentos/). As questões 03 a 07 são exercícios de fixação do livro praticamente sem alteração.

---

## Questão 01 (2,0)

> [!question] Enunciado
> O modelo abaixo é um recorte de um sistema representando um jogo de cartas Paciência. A classe `Cliente` tem uma referência para a classe `Paciencia`. O `Cliente` então pode realizar chamadas ao método `mova(carta, posicaoOrigem, posicaoDestino)` da classe `Paciencia`. Desconsidere os tipos dos argumentos do método. Este método representa a implementação das regras do jogo de Paciência. Ele decide se a solicitação do cliente de mover uma carta da posição origem para a posição destino pode ou não ser realizada. Essa decisão depende das cores, numeração das cartas e pilhas do jogo (descarte, fileiras, fundações, etc.).
>
> O sistema evoluiu. Agora ele implementará o jogo **Freecell**. Neste caso, as regras para mover cartas mudam: a relação entre cores, numeração e pilhas do Freecell é diferente do Paciência. Discuta o impacto dessa modificação no sistema. Apresente a sua solução: modelo com seus principais métodos e uma explicação dos mesmos (modelo e métodos). Ou seja, explique como seu sistema funcionará, destacando os ganhos do ponto de vista da manutenibilidade. Atenha-se à parte do jogo que está representada no modelo. Se adotou um padrão, use-o para explicar sua solução.
>
> ```mermaid
> classDiagram
>     direction LR
>     class Cliente
>     class Paciencia {
>         +boolean mova(carta, posicaoOrigem, posicaoDestino)
>     }
>     Cliente o-- Paciencia
> ```

### Impacto da mudança

No modelo atual, `Cliente` depende diretamente da classe **concreta** `Paciencia`, e as regras de movimentação estão fixas dentro de `mova`. Para suportar o Freecell sem mudar o projeto, sobram duas alternativas, ambas ruins:

1. **Colocar condicionais em `mova`** (`if (tipoJogo == FREECELL) ... else ...`). A classe `Paciencia` passa a conter regras de dois jogos (baixa coesão, e o nome deixa de fazer sentido). Cada novo jogo (Spider, Pirâmide, ...) exige **modificar** um método que já funciona, com risco de quebrar o Paciência. É a violação direta do princípio **Aberto/Fechado**.
2. **Criar uma classe `Freecell` independente** e alterar `Cliente` para conhecê-la também. `Cliente` fica acoplado a cada jogo concreto e precisa decidir qual deles chamar, e a lógica comum tende a ser **duplicada**.

Nos dois casos, a variação (a regra do jogo) não está encapsulada, e o custo de cada novo jogo cresce.

### Solução: padrão Strategy

O que varia entre os jogos é **o algoritmo que decide se um movimento é válido**. É exatamente o problema do **Strategy**: encapsular uma família de algoritmos atrás de uma interface comum e torná-los intercambiáveis para o cliente.

Correspondência com a forma canônica do anexo:

| Papel no Strategy | Classe na solução |
|---|---|
| `Context` | `Cliente` (mantém a agregação do modelo original) |
| `Strategy` | interface `RegrasJogo` |
| `ConcreteStrategyA`, `ConcreteStrategyB` | `RegrasPaciencia`, `RegrasFreecell` |
| `AlgorithmInterface()` | `mova(carta, posicaoOrigem, posicaoDestino)` |

```mermaid
classDiagram
    direction LR
    class Cliente {
        -RegrasJogo regras
        +Cliente(RegrasJogo regras)
        +setRegras(RegrasJogo regras)
        +jogar(carta, posicaoOrigem, posicaoDestino)
    }
    class RegrasJogo {
        <<interface>>
        +boolean mova(carta, posicaoOrigem, posicaoDestino)
    }
    class RegrasPaciencia {
        +boolean mova(carta, posicaoOrigem, posicaoDestino)
    }
    class RegrasFreecell {
        +boolean mova(carta, posicaoOrigem, posicaoDestino)
    }
    Cliente o-- RegrasJogo : regras
    RegrasJogo <|.. RegrasPaciencia
    RegrasJogo <|.. RegrasFreecell
```

```java
public interface RegrasJogo {
    boolean mova(Carta carta, Posicao posicaoOrigem, Posicao posicaoDestino);
}

public class RegrasPaciencia implements RegrasJogo {
    public boolean mova(Carta carta, Posicao posicaoOrigem, Posicao posicaoDestino) {
        return corAlternada(carta, posicaoDestino) && umaAbaixo(carta, posicaoDestino);
    }
}

public class RegrasFreecell implements RegrasJogo {
    public boolean mova(Carta carta, Posicao posicaoOrigem, Posicao posicaoDestino) {
        return celulaLivre(posicaoDestino) || sequenciaValida(carta, posicaoDestino);
    }
}

public class Cliente {
    private RegrasJogo regras;

    public Cliente(RegrasJogo regras) {
        this.regras = regras;
    }

    public void setRegras(RegrasJogo regras) {
        this.regras = regras;
    }

    public void jogar(Carta carta, Posicao origem, Posicao destino) {
        if (regras.mova(carta, origem, destino)) {
            atualizarMesa(carta, origem, destino);
        }
    }
}
```

### Como funciona

- `RegrasJogo` define o **contrato** "decidir se a carta pode ir de `origem` para `destino`". `Cliente` só conhece esse contrato.
- Cada jogo é uma **estratégia concreta** que encapsula suas próprias regras de cores, numeração e pilhas: alternância de cor e fundações no Paciência; células livres e limite de cartas movidas no Freecell.
- O jogo é escolhido **fora** do `Cliente`, no momento da criação (`new Cliente(new RegrasFreecell())`, por exemplo, numa tela de seleção ou numa fábrica), e pode até ser trocado em tempo de execução com `setRegras`.
- `Cliente` continua chamando `mova(...)` exatamente como antes. A diferença é que a chamada é **polimórfica**.

### Ganhos de manutenibilidade

- **Aberto/Fechado:** um novo jogo (Spider, Pirâmide) é **uma nova classe** que implementa `RegrasJogo`. Nem `Cliente` nem as regras existentes são modificados.
- **Baixo acoplamento / Inversão de Dependências:** `Cliente` depende de uma abstração estável e não das regras concretas. Mudar as regras do Freecell não afeta o Paciência nem o cliente.
- **Alta coesão / Responsabilidade Única:** cada classe concentra as regras de um único jogo, sem condicionais por tipo de jogo.
- **Composição em vez de herança:** a regra é um objeto **composto** no cliente e pode ser trocada em tempo de execução, sem hierarquias rígidas.
- **Testabilidade:** cada conjunto de regras é testado isoladamente com testes de unidade (`RegrasFreecellTest`), e `Cliente` pode ser testado com uma estratégia dublê.

> [!note]- Alternativa aceitável: Template Method
> Se os dois jogos compartilharem um **esqueleto fixo** de validação, com passos que variam, pode-se usar Template Method: uma classe abstrata `JogoDeCartas` com o método-template `final boolean mova(...)`, que chama, em ordem, `origemValida(...)`, `destinoAceita(...)` e `respeitaLimites(...)`, e subclasses `Paciencia` e `Freecell` que implementam esses passos primitivos.
>
> ```mermaid
> classDiagram
>     class JogoDeCartas {
>         <<abstract>>
>         +mova(carta, origem, destino) boolean
>         #origemValida(carta, origem)* boolean
>         #destinoAceita(carta, destino)* boolean
>     }
>     class Paciencia {
>         #origemValida(carta, origem) boolean
>         #destinoAceita(carta, destino) boolean
>     }
>     class Freecell {
>         #origemValida(carta, origem) boolean
>         #destinoAceita(carta, destino) boolean
>     }
>     JogoDeCartas <|-- Paciencia
>     JogoDeCartas <|-- Freecell
> ```
>
> **Por que Strategy é preferível aqui:** o enunciado diz que "a relação entre cores, numeração e pilhas" muda, ou seja, muda o algoritmo inteiro e não apenas alguns passos de um roteiro comum. Além disso, Strategy usa composição (troca em tempo de execução, sem herança), enquanto Template Method amarra cada jogo a uma hierarquia. Vale citar as duas opções e justificar a escolha.

---

## Questão 02 (2,0)

> [!question] Enunciado
> Considere uma agência de viagens. Originalmente, o sistema dessa agência de viagens tratava de reservas de hotéis. Ele é representado pelo código abaixo. A empresa cresceu e os requisitos mudaram: agora a agência propõe reservas conjuntas de hotéis e compra de passagens aéreas. Ou seja, o cliente também pode comprar passagens aéreas para determinadas datas. O `Cliente` é a classe que representa os usuários do sistema. E os requisitos continuam mudando: você poderá comprar ingressos para shows, alugar carros, contratar serviços de *pet shop*, marcar encontros em sites de relacionamentos, e uma série de outros serviços que a agência pode oferecer. Cada novo serviço é implementado a partir de sua própria estrutura, ou seja, cada novo tipo de serviço tem um conjunto diferente de classes e métodos públicos variados para resolver as demandas que cada tipo de cliente vier a solicitar para o sistema. Por exemplo, alugar um carro é diferente de comprar um ingresso para show, ou de marcar um encontro. Assim, a implementação do cliente que desejar comprar um carro terá que conhecer um conjunto de classes e métodos diferentes do cliente que deseja marcar um encontro. Primeiro, você deve discutir o impacto dessas mudanças no sistema. Depois, deve discutir se é possível minimizar este impacto:
>
> - **Se sim**, diga como. É possível usar um padrão de projeto? Se sim, diga qual e proponha a solução (represente as classes com seus métodos e explique como funciona sua solução). Se não há um padrão de projeto adequado, apenas apresente sua solução.
> - **Se não**, discuta se a solução apresenta a implementação de algum padrão de projeto e qual é o padrão.
>
> ```java
> import java.util.Date;
>
> public class AgendadorHoteis {
>
>     public String getHoteis(Date inicioPeriodo, Date fimPeriodo) {
>
>         String listaHoteis = "Hoteis: ";
>
>         // Implementacao nao apresentada. Considere que esta parte do codigo realiza
>         // procedimento para agrupar hoteis no periodo e monta a variavel listaHoteis
>
>         return listaHoteis;
>     }
> }
> ```
>
> ```java
> import java.util.Date;
>
> public class Cliente {
>
>     public static void main(String[] args) {
>
>         // Considere que, de alguma forma, as variaveis
>         // inicioPeriodo e fimPeriodo sao preenchidas corretamente
>         Date inicioPeriodo = new Date();
>         Date fimPeriodo = new Date();
>
>         AgendadorHoteis propostasReservas = new AgendadorHoteis();
>
>         String agoraPossoEscolherOndeVou = propostasReservas
>             .getHoteis(inicioPeriodo, fimPeriodo);
>
>         // Cliente faz o que quer com a variavel "agoraPossoEscolherOndeVou"
>     }
> }
> ```

### Impacto das mudanças

Hoje `Cliente` instancia e chama diretamente `AgendadorHoteis`. Mantido esse estilo, cada novo serviço traz uma **nova API heterogênea** (`CompanhiaAerea.buscarVoos(ida, volta)`, `Locadora.consultarFrota(retirada, devolucao, categoria)`, `Bilheteria.listarEventos(data)`, ...), e:

- **`Cliente` fica acoplado a N classes concretas**, com assinaturas, tipos de retorno e convenções diferentes. Cada novo serviço obriga a **modificar o cliente** (violação de Aberto/Fechado), e qualquer mudança na API de um serviço se propaga para todos os clientes que o usam.
- **Baixa coesão no cliente:** ele acumula a lógica de "como falar com cada serviço" (conversões de datas, formatos de retorno, ordem de chamadas), que não é responsabilidade dele.
- **Duplicação:** clientes diferentes que usam o mesmo serviço repetem o mesmo código de integração. As **reservas conjuntas** (hotel + passagem) obrigam o cliente a orquestrar várias APIs ao mesmo tempo.
- **Custo crescente:** quanto mais serviços, mais `if`/`switch` por tipo de serviço e mais pontos a alterar em cada evolução. O sistema fica rígido justamente na dimensão que o enunciado diz que "continua mudando".

### É possível minimizar? Sim: padrão Adaptador (Adapter)

A raiz do problema é que **cada serviço tem uma interface diferente** e o cliente precisa conhecer todas. O Adaptador resolve exatamente isso: converte a interface de uma classe existente na interface que o cliente espera. Define-se **uma interface-alvo única** para todos os serviços da agência, e cada serviço ganha um **adaptador** que traduz a chamada uniforme para a API específica dele. Os serviços continuam com suas estruturas próprias, sem nenhuma alteração.

Correspondência com a forma canônica do anexo:

| Papel no Adapter | Classe na solução |
|---|---|
| `Cliente` | `Cliente` |
| `Alvo` | interface `ServicoViagem` |
| `Adapter` | `AdaptadorHotel`, `AdaptadorPassagem`, `AdaptadorCarro`, ... |
| `Adaptada` | `AgendadorHoteis`, `CompanhiaAerea`, `Locadora`, ... (código existente, intocado) |
| `pedido()` → `pedidoEspecifico()` | `consultar(inicio, fim)` → `getHoteis(inicio, fim)` / `buscarVoos(...)` / ... |

```mermaid
classDiagram
    class Cliente
    class ServicoViagem {
        <<interface>>
        +String consultar(Date inicio, Date fim)
        +boolean reservar(String opcao, Date inicio, Date fim)
    }
    class AdaptadorHotel {
        -AgendadorHoteis agendador
        +String consultar(Date inicio, Date fim)
        +boolean reservar(String opcao, Date inicio, Date fim)
    }
    class AdaptadorPassagem {
        -CompanhiaAerea companhia
        +String consultar(Date inicio, Date fim)
        +boolean reservar(String opcao, Date inicio, Date fim)
    }
    class AdaptadorCarro {
        -Locadora locadora
        +String consultar(Date inicio, Date fim)
        +boolean reservar(String opcao, Date inicio, Date fim)
    }
    class AgendadorHoteis {
        +String getHoteis(Date inicioPeriodo, Date fimPeriodo)
    }
    class CompanhiaAerea {
        +List~Voo~ buscarVoos(Date ida, Date volta)
        +Bilhete emitir(Voo voo)
    }
    class Locadora {
        +List~Carro~ consultarFrota(Date retirada, Date devolucao)
        +Contrato alugar(Carro carro)
    }
    Cliente --> ServicoViagem
    ServicoViagem <|.. AdaptadorHotel
    ServicoViagem <|.. AdaptadorPassagem
    ServicoViagem <|.. AdaptadorCarro
    AdaptadorHotel --> AgendadorHoteis
    AdaptadorPassagem --> CompanhiaAerea
    AdaptadorCarro --> Locadora
```

```java
public interface ServicoViagem {
    String consultar(Date inicio, Date fim);
    boolean reservar(String opcao, Date inicio, Date fim);
}

public class AdaptadorHotel implements ServicoViagem {
    private final AgendadorHoteis agendador = new AgendadorHoteis();

    public String consultar(Date inicio, Date fim) {
        return agendador.getHoteis(inicio, fim);
    }

    public boolean reservar(String opcao, Date inicio, Date fim) {
        return agendador.reservar(opcao, inicio, fim);
    }
}

public class AdaptadorPassagem implements ServicoViagem {
    private final CompanhiaAerea companhia = new CompanhiaAerea();

    public String consultar(Date inicio, Date fim) {
        StringBuilder sb = new StringBuilder("Voos: ");
        for (Voo v : companhia.buscarVoos(inicio, fim)) {
            sb.append(v.getCodigo()).append(" ");
        }
        return sb.toString();
    }

    public boolean reservar(String opcao, Date inicio, Date fim) {
        return companhia.emitir(companhia.porCodigo(opcao)) != null;
    }
}

public class Cliente {
    public static void main(String[] args) {
        Date inicioPeriodo = new Date();
        Date fimPeriodo = new Date();

        List<ServicoViagem> servicos = List.of(new AdaptadorHotel(), new AdaptadorPassagem());

        for (ServicoViagem s : servicos) {
            String agoraPossoEscolherOndeVou = s.consultar(inicioPeriodo, fimPeriodo);
        }
    }
}
```

### Como funciona

1. `Cliente` conhece **apenas** `ServicoViagem` e chama sempre os mesmos métodos (`consultar`, `reservar`), qualquer que seja o serviço.
2. Cada adaptador **encapsula** um objeto da classe adaptada e traduz a chamada uniforme para a API específica: converte parâmetros, chama os métodos próprios do serviço e converte o retorno para o formato esperado.
3. Para oferecer um serviço novo (pet shop, encontros), escreve-se **apenas um novo adaptador**. `Cliente`, os outros adaptadores e os serviços existentes não mudam.
4. A **reserva conjunta** vira simplesmente percorrer uma lista de `ServicoViagem` (hotel + passagem), já que todos falam a mesma "língua".

### Ganhos de manutenibilidade

- **Aberto/Fechado:** o sistema cresce por **adição** de adaptadores, não por modificação do cliente.
- **Baixo acoplamento:** `Cliente` depende de uma única interface estável. Mudanças na API de um serviço ficam **confinadas ao adaptador** daquele serviço.
- **Reuso sem alteração:** as classes de cada serviço (às vezes de terceiros ou legadas) são reaproveitadas como estão.
- **Coesão:** o código de "como falar com o serviço X" fica num só lugar, e não espalhado pelos clientes.
- **Testabilidade:** o cliente pode ser testado com um `ServicoViagem` dublê, e cada adaptador é testado isoladamente.

> [!note]- Complemento: Fachada (Facade), e por que ela sozinha não basta
> Uma resposta comum é usar apenas uma **Fachada** `AgenciaFacade` com um método por serviço (`reservarHotel(...)`, `comprarPassagem(...)`, `alugarCarro(...)`, ...). Isso de fato **esconde o subsistema** do cliente e reduz o acoplamento dele. Mas, a cada serviço novo, **a própria fachada precisa ser modificada**: ganha um método novo e passa a depender de mais uma API heterogênea. O problema de Aberto/Fechado só muda de lugar, e a fachada tende a virar uma classe enorme.
>
> As duas ideias combinam bem: a fachada oferece operações de alto nível (por exemplo, `montarPacote(inicio, fim)`) e, internamente, trabalha com uma lista de `ServicoViagem`, isto é, com os adaptadores. Assim a fachada simplifica o uso e o Adaptador garante a extensibilidade.
>
> ```mermaid
> classDiagram
>     direction LR
>     class Cliente
>     class AgenciaFacade {
>         -List~ServicoViagem~ servicos
>         +String montarPacote(Date inicio, Date fim)
>         +boolean fecharPacote(List~String~ opcoes, Date inicio, Date fim)
>     }
>     class ServicoViagem {
>         <<interface>>
>         +String consultar(Date inicio, Date fim)
>         +boolean reservar(String opcao, Date inicio, Date fim)
>     }
>     Cliente --> AgenciaFacade
>     AgenciaFacade o-- ServicoViagem
>     ServicoViagem <|.. AdaptadorHotel
>     ServicoViagem <|.. AdaptadorPassagem
> ```

---

## Questão 03 (0,5)

> [!question] Enunciado
> Uma equipe está realizando testes com o código-fonte de um sistema. Os testes envolvem a verificação de diversos componentes individualmente, bem como das interfaces entre eles. Que tipo(s) de teste(s) esta equipe está realizando?

*Origem: Cap. 8, exercício 1 (ENADE 2011).*

**Testes de unidade e testes de integração.**

- Verificar **componentes individualmente** (uma classe ou um pequeno conjunto de métodos, isolados do restante) caracteriza **testes de unidade**, a base da pirâmide de testes.
- Verificar **as interfaces entre os componentes**, isto é, se eles se comunicam corretamente quando combinados (chamadas entre classes, acesso a banco, serviços), caracteriza **testes de integração**, o nível intermediário da pirâmide.

Não se trata de teste de sistema nem de aceitação, porque esses exercitam o sistema completo pela sua interface externa, do ponto de vista do usuário, e não as peças e suas interfaces internas.

---

## Questão 04 (1,5)

> [!question] Enunciado
> Descreva três benefícios associados ao uso de testes de unidade.

*Origem: Cap. 8, exercício 2. O livro enumera exatamente os três primeiros abaixo.*

1. **Encontrar bugs cedo e mais barato.** O principal benefício é detectar defeitos **ainda durante o desenvolvimento**, antes de o código chegar à produção, quando corrigi-los é muito mais caro e os prejuízos (para usuários e para a empresa) são maiores. Como o teste exercita uma unidade pequena, a falha aponta diretamente onde está o problema.
2. **Rede de proteção contra regressões.** Uma regressão é quando uma mudança (correção de bug, nova funcionalidade ou refactoring) quebra algo que funcionava. Rodando a suíte de testes após cada mudança, a regressão é detectada na hora. Isso dá **segurança para evoluir e refatorar** o código.
3. **Documentação e especificação do código.** Os testes mostram, de forma executável e sempre atualizada, **como a unidade deve se comportar**: entradas válidas, casos-limite e exceções esperadas (os testes de `Stack` explicam o comportamento da pilha). Antes de manter um código desconhecido, o desenvolvedor costuma começar pelos testes.

Benefícios adicionais que também valem: **melhor projeto**, já que código testável tende a ter baixo acoplamento e alta coesão, porque é preciso isolar a unidade; e **execução rápida e automatizada**, que permite rodar milhares de testes em segundos, em cada build ou na integração contínua.

---

## Questão 05 (2,0)

> [!question] Enunciado
> Apresente duas vantagens e duas desvantagens do uso de arquitetura de software baseada em microsserviços.

*Origem: Cap. 7, exercícios 4 e 5.*

```mermaid
flowchart LR
    subgraph Mono["Monolito: um processo"]
        direction TB
        M1["Pedidos"] --- M2["Pagamentos"] --- M3["Catálogo"]
        M2 --- DB[("Banco único")]
    end
    subgraph Micro["Microsserviços: processos independentes"]
        direction TB
        S1["Pedidos"] -- HTTP/REST --> S2["Pagamentos"]
        S1 -- HTTP/REST --> S3["Catálogo"]
        S1 --- D1[("BD")]
        S2 --- D2[("BD")]
        S3 --- D3[("BD")]
    end
```

**Vantagens**

1. **Evolução e implantação independentes.** Cada serviço é um processo autônomo, mantido por um time pequeno, com seu próprio ciclo de releases. Um time pode colocar uma nova versão do seu serviço em produção sem coordenar o *deploy* do sistema inteiro, e as fronteiras entre serviços só podem ser cruzadas por interfaces públicas, o que reforça a modularidade. Resultado: evolução mais rápida (aplicação da Lei de Conway).
2. **Escalabilidade de granularidade fina.** Em vez de replicar o monolito inteiro (escalabilidade horizontal de tudo), replica-se **apenas o serviço que é gargalo**: seis instâncias do serviço de autenticação, por exemplo, e uma dos demais. Isso economiza recursos.

Outras vantagens que também valem: **heterogeneidade tecnológica** (cada serviço pode usar a linguagem, o framework e o banco mais adequados) e **falhas parciais** (a queda do serviço de recomendações não derruba o checkout, enquanto no monolito a falha é total).

**Desvantagens**

1. **Complexidade de sistema distribuído.** Chamadas de método viram chamadas remotas (HTTP/REST, filas). É preciso lidar com serialização, falhas de rede, *timeouts*, versionamento de APIs e observabilidade distribuída. Implantar, monitorar e depurar dezenas de serviços exige infraestrutura e cultura DevOps maduras.
2. **Latência e transações distribuídas.** Cada chamada remota é ordens de grandeza mais lenta que uma chamada local. E, como cada serviço tem **seu próprio banco**, garantir a atomicidade de uma operação que envolve vários serviços (débito no pagamento + baixa no estoque) é difícil: em geral se aceita **consistência eventual** e se usam mecanismos de compensação.

Ponto extra para a discussão: por isso microsserviços **não são bala de prata**. Para sistemas pequenos, ou cujo domínio ainda não está bem entendido, um monolito bem modularizado costuma ser a escolha inicial mais sensata.

---

## Questão 06 (2,0)

> [!question] Enunciado
> Explique o conceito de refactoring, indique ao menos dois atributos de qualidade do software que são impactados com refactoring e descreva a relação de refactoring com testes de unidade.

**Conceito.** Refactorings são **transformações de código que melhoram a manutenibilidade de um sistema sem afetar o seu funcionamento**, ou seja, que **preservam o comportamento** externamente observável. Exemplos: Extração de Método, Renomeação, Movimentação de Método, Extração de Classe, Pull Up/Push Down. Refactoring não adiciona funcionalidades e não corrige bugs: é manutenção **preventiva** contra o envelhecimento do código. Normalmente é motivado por *code smells* (código duplicado, métodos longos, classes grandes, *feature envy*, ...).

**Atributos de qualidade impactados.**

| Atributo | Como o refactoring afeta |
|---|---|
| **Manutenibilidade / modificabilidade** | Objetivo central: código mais fácil e barato de alterar e estender (menos duplicação, responsabilidades bem distribuídas) |
| **Legibilidade / compreensibilidade** | Nomes melhores, métodos curtos, menos aninhamento: o código é entendido mais rápido |
| **Testabilidade** | Extrair métodos e classes e reduzir acoplamento permite testar unidades isoladamente |
| **Modularidade / reusabilidade** | Coesão maior e acoplamento menor tornam módulos reaproveitáveis |

Atributos que **não** devem mudar: **funcionalidade/correção**, já que o comportamento é preservado. Melhorar **desempenho** não é objetivo de refactoring (é um exercício clássico do livro: a afirmação "refactorings melhoram o desempenho" é a falsa).

**Relação com testes de unidade.**

- **Testes são pré-requisito:** como não há prova formal de que a transformação preservou o comportamento, a suíte de testes de unidade é o que **verifica** isso na prática. Sem testes, refactoring é arriscado, e os desenvolvedores passam a evitá-lo ("se está funcionando, não mexe").
- **Rede de segurança em passos pequenos:** refatora-se em pequenos passos, rodando os testes a cada passo. Se algum teste falhar, desfaz-se o último passo. Testes que passavam antes e passam depois são a evidência da preservação de comportamento.
- **No TDD, refatorar é uma etapa do ciclo:** vermelho (teste falha), verde (código mínimo para passar), **refatorar** (melhorar o código mantendo os testes verdes).
- **A relação é de mão dupla:** refactoring também **melhora a testabilidade** (ao extrair um método ou quebrar uma dependência, a unidade passa a poder ser testada isoladamente), e os próprios testes podem precisar de refactoring para eliminar *test smells*.

---

## Questão 07 (2,0)

> [!question] Enunciado
> Descreva duas vantagens de um Sistema de Controle de Versões Distribuído (DVCS), como o git, quando comparado ao Sistema de Controle de Versões Centralizado, como o cvs ou svn (VCS).
>
> ```mermaid
> flowchart TB
>     subgraph VCS["VCS Centralizado: existe um único repositório, no nodo servidor"]
>         direction TB
>         S["Servidor"] --- R[("Repositório")]
>         R -. update .-> C1["Cliente"]
>         C1 -. commit .-> R
>         R -. update .-> C2["Cliente"]
>         C2 -. commit .-> R
>     end
>     subgraph DVCS["VCS Distribuído (DVCS): cada cliente possui um servidor"]
>         direction TB
>         CC["Cliente"] --- RC[("Repositório Central")]
>         RC -. pull .-> RL1[("Repositório")]
>         RL1 -. push .-> RC
>         RC -. pull .-> RL2[("Repositório")]
>         RL2 -. push .-> RC
>         CL1["Cliente"] -- commit --> RL1
>         CL2["Cliente"] -- commit --> RL2
>     end
> ```

*Origem: Cap. 10, exercício 3.*

A diferença de arquitetura: num VCS centralizado (cliente/servidor) existe **um único repositório**, no servidor, e cada `commit` e `update` passa pela rede. Num DVCS a arquitetura é *peer-to-peer*: **cada cliente tem um repositório completo** (todo o histórico) e faz `commit` localmente. A sincronização com o repositório central (que existe por convenção, não por necessidade) acontece com `push` e `pull`.

```mermaid
flowchart LR
    subgraph VCS["VCS centralizado"]
        direction TB
        R[("Repositório único")]
        C1["Cliente"] -- commit --> R
        R -- update --> C1
        C2["Cliente"] -- commit --> R
        R -- update --> C2
    end
    subgraph DVCS["DVCS"]
        direction TB
        RC[("Repositório central")]
        L1[("Repo local")] -- push --> RC
        RC -- pull --> L1
        L2[("Repo local")] -- push --> RC
        RC -- pull --> L2
        D1["Cliente"] -- commit --> L1
        D2["Cliente"] -- commit --> L2
    end
```

**Vantagens do DVCS:**

1. **Trabalho offline.** Como os commits vão primeiro para o repositório local, é possível versionar, consultar o histórico, criar branches e comparar versões **sem conexão** com a rede ou com o servidor central.
2. **Commits mais frequentes, inclusive de trabalho parcial.** Um commit local não chega imediatamente ao repositório central, então o desenvolvedor pode registrar pequenos passos intermediários, mesmo incompletos, e só publicar (`push`) quando estiver pronto. Isso gera um histórico mais granular sem atrapalhar o time.

Outras vantagens que também valem:
- **Commits mais rápidos e leves**, porque são operações locais, sem ida e volta pela rede.
- **Redundância:** cada clone é um backup completo do histórico, então o servidor deixa de ser ponto único de falha.
- **Branches e merges baratos**, que viabilizam fluxos como *feature branches* e *pull requests* (contribuição sem permissão de escrita no repositório central, como em projetos open source).
