# Simulado da Segunda Avaliação - Respostas

**PGCC007 - Engenharia de Software (2026.2)**
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

> [!info] Como ler este arquivo
> Cada questão traz o enunciado seguido da resposta. Nas questões de padrões de projeto (01 e 02), a resposta segue o roteiro cobrado: impacto da mudança, padrão escolhido (com os papéis do anexo), modelo e código, funcionamento e ganhos de manutenibilidade.
>
> Base teórica: VALENTE, *Engenharia de Software Moderna* (caps. 6 a 9, e 10 nas questões extras), com os fichamentos em [`../../fichamentos/`](../../fichamentos/).

---

## Questão 01 (2,0)

> [!question] Enunciado
> Um sistema de mensageria corporativa define a interface `Canal`, com os métodos `enviar(String mensagem)` e `String receber()`, implementada pela classe `CanalTCP`. Surgiram novos requisitos: as mensagens podem, **opcionalmente**, ser **comprimidas**, **criptografadas**, **registradas em log** e receber um **checksum** de integridade. Qualquer combinação dessas quatro funcionalidades pode ser exigida, e cada cliente do sistema escolhe a sua na configuração. A equipe começou a atender aos pedidos criando subclasses, conforme o modelo abaixo.
>
> ```mermaid
> classDiagram
>     class Canal {
>         <<interface>>
>         +enviar(String mensagem)
>         +String receber()
>     }
>     class CanalTCP {
>         +enviar(String mensagem)
>         +String receber()
>     }
>     class CanalTCPComprimido
>     class CanalTCPCriptografado
>     class CanalTCPComprimidoCriptografado
>     class CanalTCPComprimidoCriptografadoLog
>     Canal <|.. CanalTCP
>     CanalTCP <|-- CanalTCPComprimido
>     CanalTCP <|-- CanalTCPCriptografado
>     CanalTCP <|-- CanalTCPComprimidoCriptografado
>     CanalTCPComprimidoCriptografado <|-- CanalTCPComprimidoCriptografadoLog
> ```
>
> Discuta o impacto dessa estratégia no sistema. Quantas subclasses de `CanalTCP` seriam necessárias para oferecer **todas** as combinações das quatro funcionalidades? E se amanhã surgir um `CanalUDP`? Apresente a sua solução: modelo com seus principais métodos e uma explicação deles, destacando os ganhos do ponto de vista da manutenibilidade. Se adotou um padrão, use-o para explicar sua solução.

### Impacto da estratégia por herança

- **Explosão combinatória de subclasses.** Cada combinação não vazia das 4 funcionalidades opcionais vira uma subclasse: $\binom{4}{1} + \binom{4}{2} + \binom{4}{3} + \binom{4}{4} = 4 + 6 + 4 + 1 = 2^4 - 1 = 15$ subclasses de `CanalTCP`. Se a ordem importar (comprimir antes de criptografar não é o mesmo que o contrário), o número é ainda maior.
- **Com `CanalUDP`, tudo duplica:** mais 15 subclasses (`CanalUDPComprimido`, ...), 30 no total. Cada nova funcionalidade opcional também dobra a hierarquia.
- **Duplicação de código:** a lógica de compressão é repetida em todas as subclasses que comprimem. Corrigir um bug na criptografia exige alterar várias classes.
- **Rigidez:** as combinações são fixadas em tempo de compilação. Oferecer uma combinação nova exige escrever uma classe nova, e a configuração por cliente vira uma cadeia de `if`s para escolher qual subclasse instanciar.
- Viola **Prefira Composição a Herança** e **Aberto/Fechado**.

### Solução: padrão Decorador

O Decorador adiciona responsabilidades a um objeto **dinamicamente**, por **composição**: cada funcionalidade vira uma classe decoradora que **implementa a mesma interface `Canal`** e **contém** um `Canal`, ao qual delega a chamada antes ou depois de fazer seu trabalho extra. Como o decorador também é um `Canal`, decoradores podem ser empilhados em qualquer ordem e quantidade.

| Papel no Decorador (anexo) | Classe na solução |
|---|---|
| `Component` | interface `Canal` |
| `ConcreteComponent` | `CanalTCP`, `CanalUDP` |
| `Decorator` | `CanalDecorator` (abstrata, guarda `Canal canal`) |
| `ConcreteDecoratorA/B` | `CompressaoDecorator`, `CriptografiaDecorator`, `LogDecorator`, `ChecksumDecorator` |

```mermaid
classDiagram
    class Canal {
        <<interface>>
        +enviar(String mensagem)
        +String receber()
    }
    class CanalTCP {
        +enviar(String mensagem)
        +String receber()
    }
    class CanalUDP {
        +enviar(String mensagem)
        +String receber()
    }
    class CanalDecorator {
        <<abstract>>
        #Canal canal
        +CanalDecorator(Canal canal)
        +enviar(String mensagem)
        +String receber()
    }
    class CompressaoDecorator {
        +enviar(String mensagem)
        +String receber()
    }
    class CriptografiaDecorator {
        +enviar(String mensagem)
        +String receber()
    }
    class LogDecorator {
        +enviar(String mensagem)
        +String receber()
    }
    class ChecksumDecorator {
        +enviar(String mensagem)
        +String receber()
    }
    Canal <|.. CanalTCP
    Canal <|.. CanalUDP
    Canal <|.. CanalDecorator
    CanalDecorator o-- Canal : canal
    CanalDecorator <|-- CompressaoDecorator
    CanalDecorator <|-- CriptografiaDecorator
    CanalDecorator <|-- LogDecorator
    CanalDecorator <|-- ChecksumDecorator
```

```java
public abstract class CanalDecorator implements Canal {
    protected final Canal canal;

    public CanalDecorator(Canal canal) {
        this.canal = canal;
    }

    public void enviar(String mensagem) {
        canal.enviar(mensagem);
    }

    public String receber() {
        return canal.receber();
    }
}

public class CompressaoDecorator extends CanalDecorator {
    public CompressaoDecorator(Canal canal) {
        super(canal);
    }

    public void enviar(String mensagem) {
        super.enviar(Zip.comprimir(mensagem));
    }

    public String receber() {
        return Zip.descomprimir(super.receber());
    }
}

public class LogDecorator extends CanalDecorator {
    public LogDecorator(Canal canal) {
        super(canal);
    }

    public void enviar(String mensagem) {
        System.out.println("enviando: " + mensagem);
        super.enviar(mensagem);
    }

    public String receber() {
        String mensagem = super.receber();
        System.out.println("recebido: " + mensagem);
        return mensagem;
    }
}

Canal canal = new LogDecorator(new CriptografiaDecorator(new CompressaoDecorator(new CanalTCP())));
canal.enviar("ola");
```

### Como funciona

- O cliente continua programando contra `Canal`. Ele não sabe se tem um `CanalTCP` "puro" ou decorado.
- Cada decorador faz **uma coisa** e repassa a chamada ao objeto que embrulha. No exemplo, `enviar` passa por log, criptografia, compressão e, por fim, pelo TCP. Em `receber`, o caminho é o inverso.
- A combinação é montada **em tempo de execução**, a partir da configuração de cada cliente, por exemplo numa fábrica que lê a configuração e empilha os decoradores pedidos.
- `CanalUDP` ganha todas as funcionalidades de graça: `new CompressaoDecorator(new CanalUDP())`.

### Ganhos de manutenibilidade

- **De 15 (ou 30) subclasses para 4 decoradores**, mais 1 classe por canal concreto. O crescimento passa a ser **aditivo** ($n$ funcionalidades = $n$ decoradores), e não exponencial ($2^n - 1$).
- **Aberto/Fechado:** nova funcionalidade (por exemplo, `BufferDecorator`) = nova classe, sem tocar nas existentes. Novo canal = nova classe, e ele já é compatível com todos os decoradores.
- **Sem duplicação, alta coesão:** cada funcionalidade está implementada uma única vez, numa classe com uma única responsabilidade.
- **Composição em vez de herança:** combinações e ordem definidas em tempo de execução.
- **Testabilidade:** cada decorador é testado isoladamente, embrulhando um `Canal` dublê.

---

## Questão 02 (2,0)

> [!question] Enunciado
> Considere o código abaixo, de uma loja virtual. Ao finalizar um pedido, a classe `Pedido` dispara uma série de ações em outras classes.
>
> ```java
> public class Pedido {
>     private List<Item> itens;
>     private StatusPedido status;
>
>     public void finalizar() {
>         status = StatusPedido.FINALIZADO;
>         new ServicoEmail().enviarConfirmacao(this);
>         new Estoque().baixar(itens);
>         new EmissorNotaFiscal().emitir(this);
>     }
> }
> ```
>
> Os requisitos continuam mudando: agora é preciso também enviar SMS, somar pontos no programa de fidelidade e registrar o evento numa ferramenta de *analytics*. Além disso, clientes corporativos não querem receber e-mail, e no futuro outras áreas da empresa vão querer "ser avisadas" quando um pedido for finalizado. Primeiro, discuta o impacto dessas mudanças no sistema. Depois, discuta se é possível minimizar esse impacto:
>
> - **Se sim**, diga como. É possível usar um padrão de projeto? Se sim, diga qual e proponha a solução (represente as classes com seus métodos e explique como funciona sua solução). Se não há um padrão de projeto adequado, apenas apresente sua solução.
> - **Se não**, discuta se a solução apresenta a implementação de algum padrão de projeto e qual é o padrão.

### Impacto das mudanças

- **`Pedido` conhece todas as classes interessadas no evento.** Cada nova reação (SMS, fidelidade, analytics, ...) obriga a **modificar `Pedido.finalizar()`**, uma classe central do domínio, o que viola Aberto/Fechado. Remover uma reação também exige modificar `Pedido`.
- **Acoplamento alto e baixa coesão:** a classe de domínio passa a depender de infraestrutura (e-mail, SMS, ferramentas de analytics) e acumula responsabilidades que não são suas. O método cresce sem parar.
- **Regras condicionais espalhadas:** "clientes corporativos não recebem e-mail" vira um `if` dentro de `Pedido`, e cada exceção futura vira outro `if`.
- **Testabilidade ruim:** testar `finalizar()` dispara e-mails e emite notas fiscais de verdade, porque as dependências são criadas com `new` e não podem ser substituídas.
- **Uma falha numa reação** (o servidor de SMS fora do ar) pode impedir a finalização do pedido.

### É possível minimizar? Sim: padrão Observador

O problema é de **notificação um-para-muitos**: quando o estado de um objeto muda, vários outros, que o objeto não deveria precisar conhecer, querem reagir. O Observador resolve isso: o **sujeito** (`Pedido`) mantém uma lista de **observadores** que implementam uma interface comum e, ao mudar de estado, apenas percorre a lista chamando o método de atualização. Quem quer ser avisado **se registra**.

| Papel no Observador (anexo) | Classe na solução |
|---|---|
| `Sujeito` | `Pedido` (`adicionarObservador`, `removerObservador`, `notificar`) |
| `Observer` | interface `ObservadorPedido` (`pedidoFinalizado(Pedido)`) |
| `ObservadorConcreto` | `NotificadorEmail`, `NotificadorSMS`, `BaixaEstoque`, `EmissaoNotaFiscal`, `ProgramaFidelidade`, `RegistroAnalytics` |

```mermaid
classDiagram
    class Pedido {
        -List~Item~ itens
        -StatusPedido status
        -List~ObservadorPedido~ observadores
        +adicionarObservador(ObservadorPedido o)
        +removerObservador(ObservadorPedido o)
        +finalizar()
        -notificar()
    }
    class ObservadorPedido {
        <<interface>>
        +pedidoFinalizado(Pedido pedido)
    }
    class NotificadorEmail {
        +pedidoFinalizado(Pedido pedido)
    }
    class NotificadorSMS {
        +pedidoFinalizado(Pedido pedido)
    }
    class BaixaEstoque {
        +pedidoFinalizado(Pedido pedido)
    }
    class EmissaoNotaFiscal {
        +pedidoFinalizado(Pedido pedido)
    }
    class ProgramaFidelidade {
        +pedidoFinalizado(Pedido pedido)
    }
    Pedido o-- ObservadorPedido : observadores
    ObservadorPedido <|.. NotificadorEmail
    ObservadorPedido <|.. NotificadorSMS
    ObservadorPedido <|.. BaixaEstoque
    ObservadorPedido <|.. EmissaoNotaFiscal
    ObservadorPedido <|.. ProgramaFidelidade
```

```java
public interface ObservadorPedido {
    void pedidoFinalizado(Pedido pedido);
}

public class Pedido {
    private List<Item> itens;
    private StatusPedido status;
    private final List<ObservadorPedido> observadores = new ArrayList<>();

    public void adicionarObservador(ObservadorPedido o) {
        observadores.add(o);
    }

    public void removerObservador(ObservadorPedido o) {
        observadores.remove(o);
    }

    public void finalizar() {
        status = StatusPedido.FINALIZADO;
        notificar();
    }

    private void notificar() {
        for (ObservadorPedido o : observadores) {
            o.pedidoFinalizado(this);
        }
    }
}

public class NotificadorSMS implements ObservadorPedido {
    public void pedidoFinalizado(Pedido pedido) {
        gatewaySms.enviar(pedido.getCliente().getTelefone(), "Pedido confirmado");
    }
}
```

### Como funciona

1. Na montagem do sistema (num ponto de configuração ou numa fábrica), registram-se os observadores desejados: `pedido.adicionarObservador(new BaixaEstoque())`, e assim por diante. Para um cliente corporativo, simplesmente **não se registra** o `NotificadorEmail`.
2. `finalizar()` muda o estado e chama `notificar()`, que avisa cada observador **pela interface**. `Pedido` não sabe quantos nem quais são.
3. Cada observador decide o que fazer com o evento e pode consultar o pedido recebido como parâmetro (modelo *pull*) para obter os dados de que precisa.

### Ganhos de manutenibilidade

- **Aberto/Fechado:** uma nova área interessada = um novo observador registrado. `Pedido` não muda.
- **Baixo acoplamento:** o sujeito depende só da interface `ObservadorPedido`. Os observadores podem estar em outros módulos e evoluir de forma independente.
- **Coesão:** `Pedido` volta a cuidar apenas do seu estado. Cada reação fica numa classe própria.
- **Configuração em tempo de execução:** observadores podem ser adicionados ou removidos dinamicamente (regra dos clientes corporativos sem `if`).
- **Testabilidade:** `finalizar()` é testado com um observador dublê que só registra que foi chamado.

> [!note]- Observação
> Em escala arquitetural, a mesma ideia aparece como **publish/subscribe** (cap. 7): `Pedido` publicaria um evento `PedidoFinalizado` num tópico, e os serviços interessados o assinariam, ganhando também **desacoplamento no tempo** (a reação pode ocorrer depois, mesmo que o assinante esteja fora do ar no momento).

---

## Questão 03 (0,5)

> [!question] Enunciado
> Suponha duas unidades de código A e B, sendo que A depende de B. Para permitir o teste de unidade de A, foi criado um mock para B, chamado B'. O teste de unidade de A está passando. Porém, ao fazer o teste de integração com A e B, ele falha. Descreva um cenário em que isso pode acontecer.

*Origem: Cap. 8, exercício 9.*

O mock **codifica as suposições** de quem escreveu o teste sobre o comportamento de B. Se essas suposições estiverem erradas, ou se B mudar, o teste de unidade continua passando, porque testa A contra um B imaginário, e só o teste de integração revela a divergência.

**Cenário:** A chama `B.buscarCliente(id)`. No mock B', quando o `id` não existe, o método retorna `null`, e A trata esse `null` exibindo "cliente não encontrado". O B real, porém, **lança `ClienteNaoEncontradoException`** nesse caso. No teste de integração, a exceção não é tratada por A e o teste falha.

Outros cenários válidos: B' devolve valores em **reais** e B em **centavos**; B' aceita datas em qualquer formato e B exige ISO-8601; B' responde na hora e B real tem *timeout* ou exige uma conexão aberta antes da chamada.

**Lição:** mocks isolam a unidade, mas não substituem testes de integração, que verificam justamente as **interfaces** entre as unidades.

---

## Questão 04 (1,5)

> [!question] Enunciado
> Considere a classe abaixo.
>
> ```java
> public class ServicoDeFrete {
>
>     public double calcular(Pedido pedido) {
>         CorreiosAPI api = new CorreiosAPI("https://api.correios.com.br");
>         double valorBase = api.consultarPreco(pedido.getCep(), pedido.getPeso());
>         if (LocalDate.now().getDayOfWeek() == DayOfWeek.SATURDAY) {
>             return valorBase * 1.2;
>         }
>         return valorBase;
>     }
> }
> ```
>
> a. Por que é difícil escrever um bom teste de unidade para o método `calcular`? Relacione sua resposta com o conceito de **testabilidade** e com os princípios **FIRST**.
>
> b. Refatore a classe para torná-la testável e escreva um teste de unidade que verifique o acréscimo de 20% aos sábados, usando um objeto dublê (mock ou stub) no lugar da API dos Correios.

### a. Por que é difícil testar

**Testabilidade** é a facilidade de testar uma unidade isoladamente. Aqui ela é baixa por dois motivos:

1. **Dependência criada dentro do método (`new CorreiosAPI(...)`)**: o teste não tem como substituir a API real por um dublê. Todo teste faria uma **chamada de rede** a um serviço externo. Isso viola os princípios FIRST:
   - **Rápido (*Fast*)**: a chamada remota leva centenas de milissegundos ou segundos;
   - **Independente / Determinístico (*Repeatable*)**: o preço retornado pelos Correios muda, e a API pode estar fora do ar. O teste passaria ou falharia por motivos alheios ao código (teste *flaky*);
   - além disso, o resultado esperado é desconhecido, o que dificulta escrever um `assertEquals` **auto-verificável**.
2. **Dependência do relógio do sistema (`LocalDate.now()`)**: o comportamento depende do dia em que o teste roda. O caso do sábado só seria exercitado se a suíte rodasse num sábado. Também é **não determinístico**.

### b. Refatoração e teste

Aplica-se **inversão/injeção de dependências**: o serviço passa a receber pelo construtor uma **abstração** da tabela de preços e um `Clock`. Em produção, injeta-se a API real; no teste, um dublê e um relógio fixo.

```java
public interface TabelaDePrecos {
    double consultarPreco(String cep, double peso);
}

public class CorreiosAPI implements TabelaDePrecos {
    public double consultarPreco(String cep, double peso) {
        return chamarServicoRemoto(cep, peso);
    }
}

public class ServicoDeFrete {
    private final TabelaDePrecos tabela;
    private final Clock relogio;

    public ServicoDeFrete(TabelaDePrecos tabela, Clock relogio) {
        this.tabela = tabela;
        this.relogio = relogio;
    }

    public double calcular(Pedido pedido) {
        double valorBase = tabela.consultarPreco(pedido.getCep(), pedido.getPeso());
        if (LocalDate.now(relogio).getDayOfWeek() == DayOfWeek.SATURDAY) {
            return valorBase * 1.2;
        }
        return valorBase;
    }
}
```

```java
public class ServicoDeFreteTest {

    @Test
    public void testeAcrescimoDeVinteCentoAosSabados() {
        TabelaDePrecos tabela = mock(TabelaDePrecos.class);
        when(tabela.consultarPreco("44000-000", 2.0)).thenReturn(50.0);
        Clock sabado = Clock.fixed(Instant.parse("2026-12-05T10:00:00Z"), ZoneOffset.UTC);
        ServicoDeFrete servico = new ServicoDeFrete(tabela, sabado);

        double frete = servico.calcular(new Pedido("44000-000", 2.0));

        assertEquals(60.0, frete, 0.001);
    }
}
```

- O **mock** (Mockito) substitui a API: devolve sempre 50,0 para aquela entrada, sem rede. Um *stub* manual (`TabelaDePrecos tabela = (cep, peso) -> 50.0;`) também resolveria.
- O **`Clock.fixed`** congela o tempo num sábado (05/12/2026), tornando o teste determinístico. Um segundo teste com outro dia verificaria o valor sem acréscimo.
- O teste agora é rápido, determinístico, independente e auto-verificável, e a classe ficou mais desacoplada, o que é um ganho de projeto e não só de teste.

---

## Questão 05 (2,0)

> [!question] Enunciado
> Explique o que significa **desacoplamento no espaço** e **desacoplamento no tempo**. Por que arquiteturas baseadas em **filas de mensagens** e arquiteturas **publish/subscribe** oferecem essas formas de desacoplamento? Por fim, descreva um cenário em que publish/subscribe é mais adequado do que uma fila de mensagens.

*Origem: Cap. 7, exercícios 7 e 8.*

**Desacoplamento no espaço:** o produtor e o consumidor de uma mensagem **não precisam se conhecer**, isto é, não sabem o endereço, a identidade ou a quantidade um do outro. Cada um conhece apenas o intermediário (a fila ou o tópico).

**Desacoplamento no tempo:** o produtor e o consumidor **não precisam estar ativos ao mesmo tempo**. O produtor envia a mensagem e segue o trabalho; o consumidor a processa quando estiver disponível, mesmo que estivesse fora do ar no momento do envio.

**Por que filas e pub/sub oferecem isso:** em ambos há um **intermediário persistente** (o *broker*) entre as partes. A comunicação é **assíncrona**: o produtor deposita a mensagem no broker, sem chamar o consumidor diretamente (espaço), e o broker **armazena** a mensagem até que ela seja consumida (tempo). Numa chamada síncrona (REST), ao contrário, o cliente precisa saber o endereço do servidor e o servidor precisa estar no ar naquele instante.

```mermaid
flowchart LR
    subgraph Fila["Fila de mensagens: cada mensagem vai para UM consumidor"]
        direction LR
        P1["Produtor"] --> Q[["Fila"]] --> C1["Consumidor"]
    end
    subgraph PubSub["Publish/subscribe: cada evento vai para TODOS os assinantes"]
        direction LR
        P2["Publicador"] --> T[["Tópico"]]
        T --> A1["Assinante 1"]
        T --> A2["Assinante 2"]
        T --> A3["Assinante 3"]
    end
```

| | Fila de mensagens | Publish/subscribe |
|---|---|---|
| Destinatários | **Um** consumidor processa cada mensagem | **Todos** os assinantes do tópico recebem o evento |
| Natureza | Comando ou tarefa ("faça isto") | Evento ("isto aconteceu") |
| Uso típico | Distribuir trabalho, absorver picos | Difundir notificações para interessados variados |

**Cenário em que pub/sub é mais adequado:** numa companhia aérea, quando um voo é **cancelado**, vários sistemas precisam reagir de formas diferentes: remarcação de passageiros, envio de SMS e e-mail, reembolso, programa de milhas e painel do aeroporto. O sistema de voos publica o evento `VooCancelado` no tópico `voos`, e cada sistema interessado assina esse tópico. Com uma fila, apenas **um** consumidor receberia a mensagem, e o produtor teria que enviar uma mensagem por destinatário, conhecendo cada um. Com pub/sub, novos sistemas interessados apenas assinam o tópico, sem nenhuma mudança no publicador.

**Quando uma fila é melhor:** processar pedidos de emissão de nota fiscal, em que cada pedido deve ser tratado **uma única vez** por um dos vários *workers* disponíveis.

---

## Questão 06 (2,0)

> [!question] Enunciado
> Considere o código abaixo.
>
> ```java
> public class Relatorio {
>
>     public String gerar(Cliente c) {
>         double total = 0;
>         for (Pedido p : c.getPedidos()) {
>             if (p.getStatus().equals("PAGO")) {
>                 total += p.getValor() - p.getValor() * c.getDesconto() / 100;
>             }
>         }
>         String r = "Cliente: " + c.getNome() + "\n";
>         r += "CPF: " + c.getCpf() + "\n";
>         r += "Endereco: " + c.getRua() + ", " + c.getNumero() + " - " + c.getCidade() + "\n";
>         r += "Total pago: " + total + "\n";
>         if (total > 1000) {
>             r += "Cliente VIP\n";
>         }
>         return r;
>     }
>
>     public String gerarEtiqueta(Cliente c) {
>         return c.getNome() + "\n" + c.getRua() + ", " + c.getNumero() + " - " + c.getCidade();
>     }
> }
> ```
>
> a. Identifique pelo menos **três code smells** no código, justificando cada um, e indique o **refactoring** que o elimina.
>
> b. Apresente uma versão refatorada do código.
>
> c. Diferencie **refactorings oportunistas** de **refactorings planejados**. Qual das duas formas deve ser mais comum? Em qual delas se encaixa o refactoring que você fez?

### a. Code smells

| Smell | Onde | Refactoring indicado |
|---|---|---|
| **Método longo** | `gerar` calcula o total, monta o cabeçalho, formata o endereço e decide se o cliente é VIP: várias responsabilidades num só método | **Extração de Método** (`totalPago`, `enderecoFormatado`, ...) |
| **Inveja de funcionalidade** (*feature envy*) | O cálculo do total usa apenas dados de `Cliente` e `Pedido` (`getPedidos`, `getDesconto`, `getValor`, `getStatus`); o método "inveja" `Cliente` | **Movimentação de Método** para `Cliente` (`c.totalPago()`) |
| **Código duplicado** | A formatação do endereço aparece em `gerar` e em `gerarEtiqueta` | **Extração de Método** e movimentação para quem tem os dados |
| **Obsessão por tipos primitivos** | Status como `String` (`"PAGO"`) e endereço como três primitivos soltos (`rua`, `numero`, `cidade`) | Substituir por **enum** `StatusPedido`; **Extração de Classe** `Endereco` |
| *(Número mágico)* | `1000` como limite de cliente VIP | Extrair **constante** com nome (`LIMITE_VIP`) |

### b. Versão refatorada

```java
public enum StatusPedido { PENDENTE, PAGO, CANCELADO }

public class Endereco {
    private final String rua;
    private final int numero;
    private final String cidade;

    public String formatado() {
        return rua + ", " + numero + " - " + cidade;
    }
}

public class Pedido {
    public boolean isPago() {
        return status == StatusPedido.PAGO;
    }

    public double valorComDesconto(double percentual) {
        return valor - valor * percentual / 100;
    }
}

public class Cliente {
    private static final double LIMITE_VIP = 1000;

    public double totalPago() {
        double total = 0;
        for (Pedido p : pedidos) {
            if (p.isPago()) {
                total += p.valorComDesconto(desconto);
            }
        }
        return total;
    }

    public boolean isVip() {
        return totalPago() > LIMITE_VIP;
    }
}

public class Relatorio {

    public String gerar(Cliente c) {
        String r = "Cliente: " + c.getNome() + "\n"
                 + "CPF: " + c.getCpf() + "\n"
                 + "Endereco: " + c.getEndereco().formatado() + "\n"
                 + "Total pago: " + c.totalPago() + "\n";
        if (c.isVip()) {
            r += "Cliente VIP\n";
        }
        return r;
    }

    public String gerarEtiqueta(Cliente c) {
        return c.getNome() + "\n" + c.getEndereco().formatado();
    }
}
```

O comportamento é o mesmo (mesma saída para as mesmas entradas). Antes de refatorar, deveria existir um teste de unidade de `gerar` e `gerarEtiqueta`, a ser executado após cada passo.

### c. Oportunista x planejado

- **Refactoring oportunista:** feito **no meio de outra tarefa** (corrigir um bug, implementar uma funcionalidade), quando o desenvolvedor percebe que um trecho mal estruturado está atrapalhando. É pequeno e rápido, e segue a ideia de "deixar o código melhor do que encontrou". Exemplo: ao mudar o relatório, extrair `enderecoFormatado` para não duplicar o código.
- **Refactoring planejado:** reservado como uma **tarefa própria**, com tempo dedicado, porque é grande demais para caber em outra tarefa. Exemplo: separar um módulo ou trocar a arquitetura de persistência.
- **Deve ser mais comum o oportunista.** Refactorings planejados indicam que, por muito tempo, os oportunistas não foram feitos e a dívida técnica se acumulou.
- O refactoring da letra (b) é tipicamente **oportunista**: são transformações locais, feitas por exemplo ao receber a tarefa "adicionar o telefone no relatório".

---

## Questão 07 (2,0)

> [!question] Enunciado
> Proxy, Decorador e Adaptador são padrões estruturais nos quais uma classe "embrulha" (*wraps*) um objeto de outra classe e repassa a ele as chamadas que recebe.
>
> a. Qual a **semelhança estrutural** entre esses três padrões? E qual a **diferença de propósito** entre eles? Na sua resposta, indique em quais deles o objeto embrulhador tem a **mesma interface** do objeto embrulhado.
>
> b. Dê um exemplo concreto de aplicação de cada um.

*Origem: Cap. 6, exercício 5 (adaptado), e um simulado anterior.*

### a. Semelhança e diferença

**Semelhança estrutural:** nos três, uma classe **contém uma referência** para outro objeto (composição) e **delega** a ele as chamadas que recebe, acrescentando algo antes ou depois. O cliente fala com o embrulhador achando que fala com um objeto "normal".

**Diferença de propósito:**

| Padrão | Interface do embrulhador | Propósito |
|---|---|---|
| **Proxy** | **Igual** à do objeto real (`Subject`) | **Controlar o acesso** ao objeto, em geral por requisitos não funcionais: cache, controle de acesso, *lazy loading*, acesso remoto. Não muda o que o objeto faz, muda **como e quando** se chega a ele. Normalmente há um único proxy. |
| **Decorador** | **Igual** à do objeto decorado (`Component`) | **Adicionar funcionalidades** ao objeto dinamicamente, por composição, como alternativa à herança. Decoradores são **empilháveis** em qualquer combinação. |
| **Adaptador** | **Diferente**: implementa a interface que o cliente espera (`Alvo`) e embrulha um objeto com outra interface (`Adaptada`) | **Converter uma interface em outra**, para que classes incompatíveis trabalhem juntas sem alterá-las. Não acrescenta comportamento, só traduz. |

Resumindo: **Proxy e Decorador preservam a interface**; o primeiro **controla o acesso** e o segundo **acrescenta comportamento**. O **Adaptador muda a interface**.

### b. Exemplos

- **Proxy:** `BookSearchProxy implements BookSearchInterface`, que antes de chamar o serviço real de busca de livros verifica se o resultado já está num **cache** (exemplo do livro). Outros: um proxy que verifica permissão do usuário; um proxy remoto (stub RMI/gRPC) que esconde a comunicação pela rede.
- **Decorador:** `ZipChannel` e `BufferChannel` sobre um `TCPChannel`, como em `new ZipChannel(new BufferChannel(new TCPChannel()))`, que acrescentam compressão e buffer à transmissão (exemplo do livro). Também `BufferedInputStream` sobre `FileInputStream` no `java.io`.
- **Adaptador:** o sistema controla projetores pela interface `Projetor` (`liga()`), mas o projetor da Samsung oferece `turnOn()`. `AdaptadorProjetorSamsung implements Projetor` embrulha o `ProjetorSamsung` e traduz `liga()` em `turnOn()` (exemplo do livro). Outro: adaptar várias APIs de pagamento a uma interface `GatewayPagamento` comum.

---

## Questões extras de revisão

> [!example]- E1. Quatro funcionalidades opcionais por herança (Cap. 6, ex. 7)
> Com herança, uma subclasse por combinação não vazia: $2^4 - 1 = 15$ subclasses ($4 + 6 + 4 + 1$). Com o Decorador, bastam **4 decoradores**, combinados em tempo de execução por composição: `new F1(new F3(new A()))`.

> [!example]- E2. Strategy, Decorador, composição e Aberto/Fechado
> **Prefira composição a herança:** herança é reuso "caixa branca", que expõe detalhes da superclasse e cria um vínculo estático e rígido. Composição é reuso "caixa preta", por interface, e pode ser trocada em tempo de execução.
> - **Strategy:** em vez de uma subclasse do contexto para cada algoritmo, o contexto **contém** um objeto estratégia (interface) e delega a ele. Trocar o algoritmo = trocar o objeto.
> - **Decorador:** em vez de uma subclasse para cada combinação de funcionalidades, os decoradores **contêm** o objeto decorado e são empilhados. Isso evita a explosão de subclasses.
>
> **Aberto/Fechado:** nos dois casos, estender o sistema = **criar uma classe nova** (nova estratégia, novo decorador) que implementa a interface existente. O contexto, o cliente e as classes já existentes **não são modificados**.

> [!example]- E3. Por que o Singleton é polêmico
> Porque é frequentemente usado para **camuflar variáveis globais**: qualquer parte do código acessa e altera o estado da instância única, o que cria acoplamento ruim e implícito. Também **dificulta testes**: o resultado de um método passa a depender de um estado global que persiste entre testes e não pode ser substituído por um dublê. O uso é legítimo para recursos que, **conceitualmente, devem ter no máximo uma instância** durante a execução (o exemplo do livro é um `Logger` único).

> [!example]- E4. Paternite
> É a **super-aplicação** de padrões de projeto: usar padrões onde uma solução simples resolveria, criando flexibilidade que nunca será usada e aumentando a complexidade. Ousterhout cita o `java.io`: para ler um arquivo com buffer é preciso empilhar decoradores (`new BufferedInputStream(new FileInputStream(nome))`), embora quase sempre se queira o buffer. Ele deveria ser o comportamento padrão. Padrões têm custo e só se justificam quando há expectativa real de mudança.

> [!example]- E5. Adaptador x Fachada; Observador e baixo acoplamento
> - **Adaptador** converte a interface de **uma** classe existente na interface **que o cliente já espera** (compatibilidade). **Fachada** cria uma interface **nova e mais simples** para um **subsistema inteiro**, escondendo várias classes (simplificação). O Adaptador é indicado ao integrar bibliotecas de terceiros ou legadas incompatíveis; a Fachada, quando um subsistema complexo é usado por muitos clientes que só precisam de algumas operações de alto nível.
> - **Observador:** o sujeito depende apenas da **interface** `Observer` e mantém uma lista de observadores registrados. Ao mudar de estado, chama `atualizar()` em cada um, sem conhecer as classes concretas. Se o sujeito chamasse diretamente as classes interessadas, cada novo interessado exigiria **modificar o sujeito** (violação de Aberto/Fechado), haveria acoplamento a classes concretas e o sujeito acumularia responsabilidades (veja a Questão 2).

> [!example]- E6. Lei de Conway e microsserviços (Cap. 7, ex. 6)
> A **Lei de Conway** (1968): organizações projetam sistemas que espelham sua estrutura de comunicação. Uma organização com times pequenos e autônomos (cerca de cinco pessoas) tende a produzir serviços pequenos e independentes. Microsserviços são uma **aplicação deliberada** dessa lei: cada time é dono de um serviço, que desenvolve, testa, implanta e opera de forma independente, com seu próprio regime de releases e sua própria tecnologia. A comunicação entre times espelha a comunicação entre serviços, por interfaces bem definidas. Muitas empresas fazem o caminho inverso de propósito: organizam os times conforme a arquitetura desacoplada que desejam ter (a chamada *manobra inversa de Conway*).

> [!example]- E7. Microsserviços não são bala de prata
> Desvantagens (cap. 7): **complexidade** de sistema distribuído (protocolos, serialização, falhas de rede), **latência** maior nas chamadas remotas e **transações distribuídas** difíceis, já que cada serviço tem seu banco e se aceita consistência eventual. Somam-se a necessidade de infraestrutura e cultura DevOps maduras e a dificuldade de testar e depurar fluxos que atravessam vários serviços.
>
> **Por que não começar com microsserviços:** no início, o domínio ainda não é bem entendido, então as **fronteiras entre serviços tendem a ser traçadas no lugar errado**. Corrigi-las depois é caro, porque envolve APIs, bancos e implantações separadas. O resultado costuma ser um **"monolito distribuído"**: serviços que precisam mudar e ser implantados juntos e que conversam o tempo todo, somando os custos dos dois mundos sem os benefícios de nenhum. A recomendação usual é começar com um **monolito bem modularizado** e extrair serviços quando houver justificativa (escalabilidade, autonomia de times).

> [!example]- E8. Regra das camadas
> Numa arquitetura em camadas, **a camada $n$ só pode usar serviços da camada imediatamente inferior, $n-1$** (as dependências descem e nunca sobem). Na arquitetura em três camadas: **interface → lógica de negócio (aplicação) → banco de dados**. Se a interface acessar o banco diretamente, ela passa a depender dos detalhes de persistência (tabelas, SQL), o que viola o **ocultamento de informação**: mudar o esquema do banco quebra as telas. Além disso, regras de negócio tendem a ser duplicadas na interface, e perde-se a possibilidade de trocar uma camada sem afetar as outras.

> [!example]- E9. Controlador no MVC clássico x MVC web (Cap. 7, ex. 3)
> No MVC, o **Controlador** trata as **entradas do usuário** e coordena **Visão** e **Modelo**. Ele não deve conter regras de negócio, que ficam no Modelo. Colocá-las no controlador (*fat controller*) impede reusar a regra em outra interface e dificulta testá-la sem simular requisições.
> - **MVC clássico** (interfaces gráficas, Smalltalk-80): cada visão tem seu controlador, que trata **eventos de baixo nível** de mouse e teclado. O modelo notifica as visões quando muda (Observador).
> - **MVC web** (Rails, Spring MVC, Django): o controlador trata **requisições HTTP** roteadas por URL, chama o modelo e escolhe a visão (template) que gera a resposta HTML ou JSON. Não há notificação direta do modelo para a visão, porque cada requisição gera uma página nova.

> [!example]- E10. Pirâmide de testes
> Recomendação genérica: **70% testes de unidade, 20% de integração (serviços) e 10% de sistema (ponta a ponta/interface)**. Quanto mais alto na pirâmide, maior o escopo e o realismo do teste, mas ele também fica **mais lento, mais caro de escrever e manter, mais frágil** (quebra com mudanças de interface) e **pior para localizar a causa** de uma falha. Testes de unidade são rápidos, baratos e apontam exatamente a unidade defeituosa, então formam a base. Os níveis superiores verificam o que a unidade não alcança (integração real e fluxo do usuário), em menor quantidade.

> [!example]- E11. Teste flaky
> É um teste com **resultado não determinístico**: às vezes passa, às vezes falha, **sem que o código tenha mudado**. Viola o princípio *Repeatable* do FIRST. Causas comuns: dependência de **tempo** (`Thread.sleep` esperando uma thread assíncrona, como no exemplo do livro, ou `now()`), concorrência, ordem de execução entre testes que compartilham estado e acesso a rede ou serviços externos. É danoso porque **destrói a confiança na suíte**: os desenvolvedores passam a ignorar falhas ("é flaky, roda de novo"), e falhas reais passam despercebidas, o que corrói a integração contínua. Um estudo do Google relatou que cerca de 16% dos seus testes tinham algum grau de não determinismo.

> [!example]- E12. Ciclo do TDD
> 1. **Vermelho:** escreve-se um teste para uma funcionalidade que ainda não existe. Ele falha (às vezes nem compila).
> 2. **Verde:** escreve-se o **mínimo** de código para o teste passar.
> 3. **Refatorar:** melhora-se o código (e o teste), mantendo todos os testes verdes.
>
> Os **passos pequenos** (*baby steps*) da etapa verde garantem que cada linha de produção seja motivada e coberta por um teste e que, se algo quebrar, a causa esteja no último pequeno passo. Também evitam implementar especulativamente o que ainda não foi pedido. O projeto vai emergindo nas refatorações. TDD também melhora o projeto, porque o desenvolvedor é o primeiro cliente da própria interface, e isso força código testável e desacoplado.

> [!example]- E13. Excesso de mocks
> Mocks **aumentam o acoplamento entre o teste e a implementação** do método testado: o teste passa a saber quais métodos de quais dependências são chamados, e em que ordem. Assim, um refactoring interno que preserva o comportamento pode quebrar o teste, o que é um falso negativo. Além disso, testes com muitos mocks podem passar mesmo quando a integração real falha (Questão 3). Devem ser usados para dependências lentas, não determinísticas ou externas, e não para tudo.

> [!example]- E14. Alternativa falsa (Cap. 9, ex. 1)
> **(e)**. Refactorings visam a **manutenibilidade**, não o desempenho. Alguns até pioram um pouco o tempo de execução (mais métodos, mais indireção), em troca de clareza. Melhorias de desempenho são otimizações, não refactorings.

> [!example]- E15. Refactorings inversos (Cap. 9, ex. 4)
> **Extração de Método** e **Inline de Método**: o segundo reinsere o corpo do método extraído nos pontos de chamada, desfazendo o primeiro. Outros pares: **Pull Up** e **Push Down**, e **Renomeação** de `x` para `y` seguida de `y` para `x`.

> [!example]- E16. Dívida técnica
> Termo de Ward Cunningham (1992) para os **problemas técnicos que dificultam a manutenção e a evolução** de um sistema: falta de testes, *code smells*, arquitetura degradada (*big ball of mud*), ausência de documentação. A analogia é financeira:
> - **Principal** é o esforço para eliminar a dívida (refatorar o módulo);
> - **Juros** são o esforço extra pago em cada mudança enquanto a dívida existe. Se uma funcionalidade levaria 2 dias sem a dívida e leva 3 com ela, 1 dia são juros.
>
> Refactorings oportunistas, feitos continuamente, impedem que a dívida cresça. Refactorings planejados pagam o principal de dívidas grandes quando os juros ficam altos demais.

> [!example]- E17. CI, entrega contínua, deployment contínuo (Cap. 10, ex. 5)
> - **Integração contínua (CI):** os desenvolvedores integram seu código ao branch principal **com frequência** (ao menos diariamente), e cada integração é verificada por **build e testes automatizados** num servidor de CI. Evita os "infernos de merge" de branches longos.
> - **Entrega contínua (*continuous delivery*):** o código no branch principal está **sempre pronto** para ir para produção. O deploy é automatizado, mas a decisão de liberá-lo é **manual** (de negócio).
> - **Deployment contínuo:** todo commit que passa pelo pipeline vai **automaticamente** para produção, em questão de horas. Não é recomendável para sistemas desktop, apps móveis e software embarcado, cuja atualização não é transparente para o usuário.
>
> Cada prática pressupõe a anterior: CI ⊂ entrega contínua ⊂ deployment contínuo.

> [!example]- E18. Problema das feature flags (Cap. 10, ex. 9)
> As flags **aumentam a complexidade do código**: surgem condicionais `if (flag)` espalhados e caminhos de execução combinados que também precisam ser testados. Se não forem **removidas** depois que a funcionalidade é liberada, viram código morto e **dívida técnica**. Também há duplicação temporária, já que a versão antiga e a nova da funcionalidade convivem no código.
