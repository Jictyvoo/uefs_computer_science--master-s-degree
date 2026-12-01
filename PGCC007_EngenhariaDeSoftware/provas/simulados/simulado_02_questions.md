# Simulado da Segunda Avaliação

**PGCC007 - Engenharia de Software (2026.2)**
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

> [!info] Regras
> Mesmo formato da [Segunda Avaliação](../prova_02/prova_02_questions.md), cobrindo os caps. 6 (Padrões de Projeto), 7 (Arquitetura), 8 (Testes) e 9 (Refactoring) de VALENTE, *Engenharia de Software Moderna*. A avaliação é formada por 7 questões dissertativas e deve ser respondida sem nenhum tipo de consulta.
>
> As duas primeiras questões (Questões 01 e 02) são sobre padrões de projeto. Você pode escolher uma das duas para responder. O valor é 2,0 pontos. Se você responder as duas, vai receber um ponto extra, até o limite de 10,0 pontos, que só vale se você acertar as duas questões. As formas canônicas dos padrões estão no anexo da [Segunda Avaliação](../prova_02/prova_02_questions.md).
>
> As questões 03 e 04 são sobre teste de software. A Questão 03 vale 0,5 ponto e a Questão 04 vale 1,5 ponto. As demais questões valem 2,0 pontos.
>
> Depois das 7 questões há uma lista de **questões extras de revisão**, que não entram na nota.

---

## Questão 01 (2,0)

Um sistema de mensageria corporativa define a interface `Canal`, com os métodos `enviar(String mensagem)` e `String receber()`, implementada pela classe `CanalTCP`. Surgiram novos requisitos: as mensagens podem, **opcionalmente**, ser **comprimidas**, **criptografadas**, **registradas em log** e receber um **checksum** de integridade. Qualquer combinação dessas quatro funcionalidades pode ser exigida, e cada cliente do sistema escolhe a sua na configuração. A equipe começou a atender aos pedidos criando subclasses, conforme o modelo abaixo.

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
    class CanalTCPComprimido
    class CanalTCPCriptografado
    class CanalTCPComprimidoCriptografado
    class CanalTCPComprimidoCriptografadoLog
    Canal <|.. CanalTCP
    CanalTCP <|-- CanalTCPComprimido
    CanalTCP <|-- CanalTCPCriptografado
    CanalTCP <|-- CanalTCPComprimidoCriptografado
    CanalTCPComprimidoCriptografado <|-- CanalTCPComprimidoCriptografadoLog
```

Discuta o impacto dessa estratégia no sistema. Quantas subclasses de `CanalTCP` seriam necessárias para oferecer **todas** as combinações das quatro funcionalidades? E se amanhã surgir um `CanalUDP`? Apresente a sua solução: modelo com seus principais métodos e uma explicação deles, destacando os ganhos do ponto de vista da manutenibilidade. Se adotou um padrão, use-o para explicar sua solução.

---

## Questão 02 (2,0)

Considere o código abaixo, de uma loja virtual. Ao finalizar um pedido, a classe `Pedido` dispara uma série de ações em outras classes.

```java
public class Pedido {
    private List<Item> itens;
    private StatusPedido status;

    public void finalizar() {
        status = StatusPedido.FINALIZADO;
        new ServicoEmail().enviarConfirmacao(this);
        new Estoque().baixar(itens);
        new EmissorNotaFiscal().emitir(this);
    }
}
```

Os requisitos continuam mudando: agora é preciso também enviar SMS, somar pontos no programa de fidelidade e registrar o evento numa ferramenta de *analytics*. Além disso, clientes corporativos não querem receber e-mail, e no futuro outras áreas da empresa vão querer "ser avisadas" quando um pedido for finalizado. Primeiro, discuta o impacto dessas mudanças no sistema. Depois, discuta se é possível minimizar esse impacto:

- **Se sim**, diga como. É possível usar um padrão de projeto? Se sim, diga qual e proponha a solução (represente as classes com seus métodos e explique como funciona sua solução). Se não há um padrão de projeto adequado, apenas apresente sua solução.
- **Se não**, discuta se a solução apresenta a implementação de algum padrão de projeto e qual é o padrão.

---

## Questão 03 (0,5)

Suponha duas unidades de código A e B, sendo que A depende de B. Para permitir o teste de unidade de A, foi criado um mock para B, chamado B'. O teste de unidade de A está passando. Porém, ao fazer o teste de integração com A e B, ele falha. Descreva um cenário em que isso pode acontecer.

---

## Questão 04 (1,5)

Considere a classe abaixo.

```java
public class ServicoDeFrete {

    public double calcular(Pedido pedido) {
        CorreiosAPI api = new CorreiosAPI("https://api.correios.com.br");
        double valorBase = api.consultarPreco(pedido.getCep(), pedido.getPeso());
        if (LocalDate.now().getDayOfWeek() == DayOfWeek.SATURDAY) {
            return valorBase * 1.2;
        }
        return valorBase;
    }
}
```

a. Por que é difícil escrever um bom teste de unidade para o método `calcular`? Relacione sua resposta com o conceito de **testabilidade** e com os princípios **FIRST**.

b. Refatore a classe para torná-la testável e escreva um teste de unidade que verifique o acréscimo de 20% aos sábados, usando um objeto dublê (mock ou stub) no lugar da API dos Correios.

---

## Questão 05 (2,0)

Explique o que significa **desacoplamento no espaço** e **desacoplamento no tempo**. Por que arquiteturas baseadas em **filas de mensagens** e arquiteturas **publish/subscribe** oferecem essas formas de desacoplamento? Por fim, descreva um cenário em que publish/subscribe é mais adequado do que uma fila de mensagens.

---

## Questão 06 (2,0)

Considere o código abaixo.

```java
public class Relatorio {

    public String gerar(Cliente c) {
        double total = 0;
        for (Pedido p : c.getPedidos()) {
            if (p.getStatus().equals("PAGO")) {
                total += p.getValor() - p.getValor() * c.getDesconto() / 100;
            }
        }
        String r = "Cliente: " + c.getNome() + "\n";
        r += "CPF: " + c.getCpf() + "\n";
        r += "Endereco: " + c.getRua() + ", " + c.getNumero() + " - " + c.getCidade() + "\n";
        r += "Total pago: " + total + "\n";
        if (total > 1000) {
            r += "Cliente VIP\n";
        }
        return r;
    }

    public String gerarEtiqueta(Cliente c) {
        return c.getNome() + "\n" + c.getRua() + ", " + c.getNumero() + " - " + c.getCidade();
    }
}
```

a. Identifique pelo menos **três code smells** no código, justificando cada um, e indique o **refactoring** que o elimina.

b. Apresente uma versão refatorada do código.

c. Diferencie **refactorings oportunistas** de **refactorings planejados**. Qual das duas formas deve ser mais comum? Em qual delas se encaixa o refactoring que você fez?

---

## Questão 07 (2,0)

Proxy, Decorador e Adaptador são padrões estruturais nos quais uma classe "embrulha" (*wraps*) um objeto de outra classe e repassa a ele as chamadas que recebe.

a. Qual a **semelhança estrutural** entre esses três padrões? E qual a **diferença de propósito** entre eles? Na sua resposta, indique em quais deles o objeto embrulhador tem a **mesma interface** do objeto embrulhado.

b. Dê um exemplo concreto de aplicação de cada um.

---

## Questões extras de revisão

Não valem nota. Cobrem tópicos dos caps. 6 a 9 (e do cap. 10, que caiu na Segunda Avaliação) que ficaram de fora das 7 questões principais.

**Cap. 6 - Padrões de Projeto**

E1. Suponha uma classe base A, à qual queremos adicionar quatro funcionalidades opcionais F1, F2, F3 e F4, em qualquer ordem. Se usarmos herança, quantas subclasses de A teremos que implementar? Como o Decorador resolve isso? *(Cap. 6, ex. 7)*

E2. Explique como os padrões **Strategy** e **Decorador** colocam em prática os princípios **Prefira Composição a Herança** e **Aberto/Fechado**.

E3. Por que o **Singleton** é o padrão mais polêmico do GoF? Quando seu uso é legítimo?

E4. O que é **paternite** (*patternitis*)? Dê um exemplo citado por Ousterhout.

E5. Qual a diferença entre **Adaptador** e **Fachada**? E por que, no **Observador**, o sujeito fica desacoplado dos observadores?

**Cap. 7 - Arquitetura**

E6. Explique a relação entre a **Lei de Conway** e microsserviços. *(Cap. 7, ex. 6)*

E7. Por que microsserviços **não são uma bala de prata**? Por que começar um projeto novo diretamente com microsserviços pode ser uma armadilha? *(Cap. 7, ex. 5, ampliado)*

E8. Na **arquitetura em camadas**, qual é a regra de dependência entre as camadas? Por que a camada de interface não deve acessar diretamente o banco de dados?

E9. No **MVC**, qual a responsabilidade do Controlador? O que muda entre o controlador do MVC clássico (interfaces gráficas) e o de um framework web como Rails? *(Cap. 7, ex. 3)*

**Cap. 8 - Testes**

E10. Quais as proporções recomendadas para cada nível da **pirâmide de testes** e qual a justificativa?

E11. O que é um **teste flaky**? Cite uma causa comum e explique por que é danoso.

E12. Descreva o ciclo **vermelho-verde-refatorar** do TDD. Por que, na etapa verde, escreve-se apenas o código mínimo para o teste passar?

E13. Qual a principal desvantagem do uso excessivo de mocks?

**Cap. 9 - Refactoring**

E14. Marque a alternativa **falsa**: (a) refactorings melhoram o projeto de um sistema; (b) tornam o código mais fácil de entender; (c) facilitam a localização e a correção de bugs futuros; (d) aceleram a implementação de novas funcionalidades; (e) melhoram o desempenho de um sistema, em termos de tempo de execução. *(Cap. 9, ex. 1)*

E15. Escreva o nome de dois refactorings A e B que, executados em sequência, não produzem impacto no código (B reverte A). *(Cap. 9, ex. 4)*

E16. O que é **dívida técnica**? O que são o "principal" e os "juros" da dívida?

**Cap. 10 - DevOps**

E17. Defina e diferencie **integração contínua**, **entrega contínua** e **deployment contínuo**. *(Cap. 10, ex. 5)*

E18. Descreva um problema que surge ao usar **feature flags** para delimitar código que ainda não está pronto para produção. *(Cap. 10, ex. 9)*
