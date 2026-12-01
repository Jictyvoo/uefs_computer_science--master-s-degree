# Simulado da Primeira Avaliação - Respostas

**PGCC007 - Engenharia de Software (2026.2)**
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

> [!info] Como ler este arquivo
> Cada questão traz o enunciado seguido da resposta.
>
> Base teórica: VALENTE, *Engenharia de Software Moderna* (caps. 1 a 5), com os fichamentos em [`../../fichamentos/`](../../fichamentos/). Todas as questões são exercícios de fixação do livro, algumas ampliadas.

---

## Questão 01 (1,6)

> [!question] Enunciado
> Alguns estudos mostram que os custos com manutenção e evolução podem alcançar 80% ou mais dos custos totais de um sistema de software, durante todo o seu ciclo de vida. Explique por que esse valor é tão alto. Em seguida, descreva os tipos de manutenção de software (**corretiva**, **preventiva**, **adaptativa**, **refactoring** e **evolutiva**), dando um exemplo de cada um.

*Origem: Cap. 1, exercício 7 (ampliado).*

**Por que o custo é tão alto.** Um sistema de software bem-sucedido é usado por anos, às vezes décadas, e durante todo esse tempo sofre **pressão contínua por mudanças**: as dificuldades essenciais de **conformidade** e **facilidade de mudanças** descritas por Brooks. A legislação muda, os clientes pedem funcionalidades novas, a tecnologia ao redor (sistema operacional, bibliotecas, banco de dados) evolui e bugs continuam aparecendo. O desenvolvimento inicial é uma fase curta, enquanto a manutenção dura toda a vida útil do sistema. Além disso, cada mudança exige **entender** um código grande e complexo, muitas vezes escrito por outras pessoas e mal documentado, e o custo de entender cresce à medida que o sistema envelhece e acumula dívida técnica (Leis de Lehman: a complexidade aumenta se nada for feito para reduzi-la). Por fim, quanto mais bem-sucedido o sistema, mais ele é usado e mais mudanças recebe.

**Tipos de manutenção:**

| Tipo | Objetivo | Exemplo |
|---|---|---|
| **Corretiva** | Corrigir bugs **reportados** por usuários ou desenvolvedores | Corrigir o cálculo errado do saldo que um cliente reclamou |
| **Preventiva** | Corrigir bugs **latentes**, que ainda não causaram falhas aos usuários | Corrigir o tratamento de datas antes do "bug do ano 2000" se manifestar |
| **Adaptativa** | Adaptar o sistema a mudanças no **ambiente**: tecnologia, legislação, integração com outros sistemas, novos clientes | Ajustar o sistema a uma nova regra de cálculo de impostos ou migrar para uma nova versão do banco de dados |
| **Refactoring** | Melhorar o código ou o projeto **preservando o comportamento** | Renomear métodos, extrair funções, quebrar uma classe grande em classes menores |
| **Evolutiva** | Incluir **novas funcionalidades** ou aperfeiçoamentos importantes | Adicionar pagamento por Pix a uma loja virtual |

---

## Questão 02 (1,4)

> [!question] Enunciado
> Explique por que testes podem ser considerados tanto uma atividade de **verificação** como de **validação** de software. Por que testes não conseguem provar a ausência de bugs?

*Origem: Cap. 1, exercícios 3 e 4.*

**Verificação** garante que o sistema atende à sua **especificação** ("estamos implementando o sistema corretamente?"). **Validação** garante que o sistema atende às **necessidades dos clientes** ("estamos implementando o sistema correto?"). As duas coisas são diferentes porque a especificação pode não expressar o que o cliente realmente quer, por exemplo por um erro no levantamento de requisitos.

Testes servem às duas:
- quando o teste compara o comportamento do código com o que está **especificado** (testes de unidade e de integração escritos pelos desenvolvedores a partir dos requisitos), ele faz **verificação**;
- quando o teste é feito **pelo cliente ou usuário**, com o sistema completo e do ponto de vista do negócio (testes de aceitação, testes alfa e beta), ele faz **validação**.

**Por que testes não provam a ausência de bugs:** um teste executa o programa com **algumas** entradas, escolhidas entre um espaço de entradas e estados praticamente infinito. Um teste exaustivo é inviável: só um programa com um único inteiro de 64 bits como entrada exigiria $2^{64}$ casos, o que levaria séculos. Assim, se um teste falha, prova-se que existe um bug; se todos passam, sabe-se apenas que não há bugs **naqueles casos testados**. Como disse Dijkstra: "testes de software mostram a presença de bugs, mas não a sua ausência".

---

## Questão 03 (1,4)

> [!question] Enunciado
> Quais são as principais diferenças entre **Scrum** e **Kanban**? Na sua resposta, explique o que são e para que servem os **limites WIP** (*Work in Progress*).

*Origem: Cap. 2, exercício 10 (ampliado).*

| | Scrum | Kanban |
|---|---|---|
| **Iterações** | Trabalho organizado em **sprints** de duração fixa (até um mês) | **Fluxo contínuo**, sem sprints |
| **Papéis** | Dono do Produto, Scrum Master e Desenvolvedores | Não define papéis |
| **Eventos** | Planejamento do sprint, reuniões diárias, revisão e retrospectiva | Não define eventos obrigatórios |
| **Compromisso** | O time seleciona um conjunto de histórias para o sprint (backlog do sprint) | O trabalho é **puxado** do backlog quando há capacidade |
| **Quadro** | O Quadro Scrum é "zerado" a cada sprint | O Quadro Kanban é permanente e reflete o fluxo de todas as etapas |
| **Controle da carga** | Pela velocidade do time em cada sprint | Pelos **limites WIP** de cada etapa |

Em resumo, Kanban é mais simples e menos prescritivo que Scrum. O ponto em comum é o uso de um quadro para tornar o trabalho visível.

**Limites WIP:** cada coluna (etapa) do quadro Kanban tem um número máximo de itens que podem estar nela ao mesmo tempo (*work in progress*). Um item só pode ser puxado para uma etapa se o limite dela ainda não foi atingido. Servem para garantir um **ritmo sustentável**: evitam que o time fique sobrecarregado, começando muitas tarefas e terminando poucas, e evidenciam gargalos. Se uma etapa está no limite, o time precisa ajudar a desafogá-la antes de puxar trabalho novo. Os limites podem ser calculados pela Lei de Little (WIP = *throughput* × *lead time*), com uma margem de segurança.

---

## Questão 04 (1,4)

> [!question] Enunciado
> Qual a diferença entre um **Produto Mínimo Viável (MVP)** e o produto obtido na primeira iteração de um método ágil, como XP ou Scrum? Explique o ciclo **construir-medir-aprender** proposto por Lean Startup.

*Origem: Cap. 3, exercício 11 (ampliado).*

A diferença está no **objetivo**. O **MVP** é construído para **testar uma hipótese de negócio**: descobrir se existe mercado para o produto, se os usuários querem aquilo. É um experimento, que pode inclusive mostrar que a ideia deve ser abandonada ou mudada (pivotar). Ele só precisa ter a qualidade mínima necessária para obter essa resposta, e às vezes nem é software de verdade (a parte operacional pode ser feita manualmente). Já o produto da primeira iteração de um método ágil parte do pressuposto de que **já se sabe o que deve ser construído**: os requisitos existem e o cliente quer o sistema. A iteração entrega um incremento funcional de um produto que vai continuar sendo desenvolvido e mantido, com a qualidade de um produto real.

**Ciclo construir-medir-aprender (Lean Startup):**
1. **Construir:** a partir de uma ideia, implementa-se um MVP para testá-la.
2. **Medir:** o MVP é disponibilizado a usuários reais e coletam-se métricas (acessos, conversões, retenção, receita).
3. **Aprender:** com os dados, decide-se entre **perseverar** (a hipótese foi confirmada e o produto segue), **pivotar** (mudar a ideia, o público ou os requisitos e construir um novo MVP) ou **abandonar** a ideia.

O ciclo se repete até se chegar a um produto com mercado comprovado, ao menor custo possível.

---

## Questão 05 (1,4)

> [!question] Enunciado
> Explique e discuta os três usos possíveis de UML: (a) UML como *blueprint*; (b) UML como linguagem de programação; (c) UML como esboço (*sketch*). Qual deles é o mais comum em métodos ágeis? Por quê?

*Origem: Cap. 4, exercício 1.*

**(a) UML como *blueprint*:** uso imaginado pelos criadores da UML nos anos 90. Após o levantamento de requisitos, analistas produzem modelos **completos e detalhados** do sistema, como plantas técnicas, usando ferramentas CASE, e os entregam aos programadores para codificação. É coerente com processos como Waterfall e o Processo Unificado, mas está cada vez mais raro, porque exige uma longa fase de projeto antes do código (*big design up front*).

**(b) UML como linguagem de programação:** uso defendido pela OMG após a padronização. O código seria **gerado automaticamente** a partir dos modelos (Desenvolvimento Dirigido por Modelos, MDD), eliminando a fase de codificação. Para isso, a UML ganhou muitos recursos e ficou pesada e complexa, mas a geração de código a partir de modelos não se popularizou na maioria dos sistemas.

**(c) UML como esboço:** diagramas **leves, informais e parciais**, muitas vezes desenhados num quadro, fotografados e apagados, usados para **comunicação entre desenvolvedores**. Aparece em duas situações: **engenharia avante**, para discutir alternativas de projeto antes de existir código, e **engenharia reversa**, para explicar uma funcionalidade já implementada. Usa-se só um subconjunto dos diagramas e não há ferramentas caras.

**Em métodos ágeis, o mais comum é o esboço**, porque não existe uma fase longa de projeto antecipado: as decisões de projeto são tomadas e refinadas a cada iteração, e o que importa é a comunicação rápida dentro do time, não documentação completa ou geração de código.

---

## Questão 06 (1,4)

> [!question] Enunciado
> Descreva três benefícios da propriedade de projeto chamada **ocultamento de informação** (*information hiding*). Por que o uso de *getters* e *setters* em todos os atributos de uma classe não garante essa propriedade?

*Origem: Cap. 5, exercício 1 (ampliado).*

Ocultamento de informação (Parnas, 1972) significa que uma classe esconde suas decisões de implementação (estruturas de dados, algoritmos) e expõe apenas uma **interface estável**. Benefícios:

1. **Desenvolvimento em paralelo:** se as classes escondem seus detalhes, desenvolvedores diferentes podem implementá-las ao mesmo tempo, combinando apenas as interfaces, o que reduz o tempo total de implementação.
2. **Flexibilidade a mudanças:** se uma classe está causando problemas de desempenho, é possível trocar sua implementação (por exemplo, por outra estrutura de dados) sem afetar o restante do sistema, desde que a interface seja mantida.
3. **Facilidade de entendimento:** um desenvolvedor novo pode trabalhar em algumas classes sem precisar entender a complexidade do sistema inteiro, apenas as interfaces das classes que elas usam.

**Por que *getters* e *setters* não garantem ocultamento:** se todo atributo privado tem um `get` e um `set` públicos, a estrutura interna da classe continua exposta, apenas por meio de métodos. Os clientes passam a depender dos detalhes da representação (nomes, tipos e existência de cada atributo), e mudar essa representação quebra todos eles. Ousterhout chama isso de **vazamento de informação**. O ocultamento está em oferecer métodos que representam **operações de negócio** (como `conta.deposita(valor)`), e não acesso direto aos dados (como `conta.setSaldo(conta.getSaldo() + valor)`).

---

## Questão 07 (1,4)

> [!question] Enunciado
> Qual princípio de projeto é violado em cada um dos trechos de código abaixo? Como você alteraria cada um para atender ao princípio?
>
> a.
>
> ```java
> void onclick() {
>   num1 = textfield1.value();
>   c1 = BD.getConta(num1);
>   num2 = textfield2.value();
>   c2 = BD.getConta(num2);
>   valor = textfield3.value();
>   beginTransaction();
>   try {
>     c1.retira(valor);
>     c2.deposita(valor);
>     commit();
>   }
>   catch () {
>     rollback();
>   }
> }
> ```
>
> b.
>
> ```java
> void sendMail(ContaBancaria conta, String msg) {
>   Cliente cliente = conta.getCliente();
>   String endereco = cliente.getMailAddress();
>   enviaMail(endereco, msg);
> }
> ```

*Origem: Cap. 5, exercícios 8 e 10.*

**(a) Responsabilidade Única (SRP).** O método `onclick`, um tratador de evento da interface, mistura três responsabilidades: **apresentação** (ler os campos da tela), **acesso a dados** (buscar contas no banco) e **regra de negócio com controle de transação** (transferir valores). Uma mudança na tela, no banco ou na regra de transferência obriga a mexer no mesmo método, e a regra não pode ser reusada nem testada sem a interface. Correção: mover a lógica para uma classe de negócio e deixar a interface apenas repassando os dados.

```java
void onclick() {
  servicoTransferencia.transfere(textfield1.value(), textfield2.value(), textfield3.value());
}

class ServicoTransferencia {
  void transfere(String num1, String num2, double valor) {
    Conta c1 = repositorio.getConta(num1);
    Conta c2 = repositorio.getConta(num2);
    beginTransaction();
    try {
      c1.retira(valor);
      c2.deposita(valor);
      commit();
    } catch (Exception e) {
      rollback();
    }
  }
}
```

**(b) Princípio de Demeter (Menor Conhecimento).** O método só deveria chamar métodos do próprio objeto, de seus atributos, de seus parâmetros ou de objetos que ele cria. Aqui ele recebe `conta` e navega até um "estranho", o `Cliente` retornado por `getCliente()`, para pedir o e-mail. Isso acopla `sendMail` à estrutura interna de `ContaBancaria` e de `Cliente`. Correção: receber diretamente o objeto de que precisa, ou pedir à conta a informação.

```java
void sendMail(Cliente cliente, String msg) {
  enviaMail(cliente.getMailAddress(), msg);
}
```

---

## Questões extras de revisão

> [!example]- E1. Dificuldade acidental (Cap. 1, ex. 1)
> Exemplos: um compilador com mensagens de erro obscuras, uma IDE que trava com frequência, um framework sem documentação, uma biblioteca com bugs. São **acidentais** porque estão ligadas à **solução tecnológica** escolhida, e não à natureza do software: podem ser resolvidas com ferramentas melhores, treinamento ou outra tecnologia. As essenciais (complexidade, conformidade, facilidade de mudanças, invisibilidade) existem qualquer que seja a ferramenta.

> [!example]- E2. Requisitos funcionais x não funcionais (Cap. 1, ex. 2)
> **Funcionais** dizem **o que** o sistema deve fazer, isto é, suas funcionalidades (informar saldo, transferir valores, emitir extrato). **Não funcionais** dizem **sob quais restrições e com qual qualidade** ele deve fazê-lo: desempenho, disponibilidade, segurança, usabilidade, portabilidade. Os não funcionais costumam ser especificados quantitativamente, com métricas (por exemplo, "tempo de resposta menor que 1 s em 95% das requisições").

> [!example]- E3. XP x Scrum (Cap. 2, ex. 2)
> A principal diferença: **XP é voltado exclusivamente para desenvolvimento de software** e inclui práticas de programação (testes de unidade, programação em pares, integração contínua, design incremental, refactoring). **Scrum é um método de gerenciamento de projetos**, que define papéis, eventos e artefatos, mas não prescreve práticas de programação. Pode ser usado até fora do desenvolvimento de software e é frequentemente combinado com práticas de XP.

> [!example]- E4. Times cross-funcionais e auto-organizáveis (Cap. 2, ex. 3)
> **Cross-funcional:** o time tem **todas as competências** necessárias para entregar o produto (programação, testes, banco de dados, interface, etc.) sem depender de pessoas de fora. **Auto-organizável:** o próprio time decide **como** fazer o trabalho (quem faz o quê, como quebrar as histórias em tarefas), sem um gerente distribuindo tarefas. O Dono do Produto diz o que fazer; o time decide como.

> [!example]- E5. Sprint review x retrospectiva (Cap. 2, ex. 6)
> A **sprint review** olha para o **produto**: o time mostra ao Dono do Produto e aos interessados o que foi implementado no sprint, que pode ser aceito ou não, e o backlog é ajustado. A **retrospectiva** olha para o **processo**: o time discute o que funcionou bem, o que não funcionou e o que vai mudar na forma de trabalhar no próximo sprint.

> [!example]- E6. 3C's (Cap. 3, ex. 3)
> **Cartão:** a história escrita pelo cliente, na sua linguagem, em poucas frases. **Conversas:** os diálogos entre clientes e desenvolvedores que detalham o que está no cartão. **Confirmação:** o teste de aceitação, de alto nível e especificado pelo cliente, que verifica se a história foi implementada como esperado.

> [!example]- E7. Gold plating (Cap. 3, ex. 7)
> É quando os desenvolvedores, **por conta própria**, sofisticam a implementação de um requisito além do que foi pedido pelo cliente (telas mais elaboradas, opções extras). Gasta esforço sem valor reconhecido pelo cliente e pode introduzir bugs. Por isso os testes de aceitação devem ser especificados pelo representante dos clientes.

> [!example]- E8. Merge x join (Cap. 4, ex. 7)
> O **merge** junta fluxos **alternativos**, que vieram de uma decisão. Basta que **um** deles chegue para a execução continuar. O **join** junta fluxos **paralelos**, que vieram de um fork, e **sincroniza**: a execução só continua quando **todos** os fluxos chegarem.

> [!example]- E9. Todo o código no `main` (Cap. 5, ex. 7)
> É um problema de **coesão**: um único método concentra todas as responsabilidades do programa (ler dados, processar, exibir), sem relação entre elas. Não há problema de acoplamento entre módulos, porque só existe um módulo; o problema é justamente a falta de decomposição.

> [!example]- E10. Substituição de Liskov
> Se B é subclasse de A, objetos de B devem poder substituir objetos de A **sem que os clientes de A percebam diferença** de comportamento. Uma subclasse não pode fortalecer pré-condições nem enfraquecer pós-condições do método redefinido. Exemplo: `A.calcula(x)` aceita qualquer `x > 0` e retorna um valor positivo; se `B.calcula(x)` só aceita `x > 10`, um cliente que chama `calcula(5)` funciona com A e quebra com B. Outro exemplo clássico: `Quadrado extends Retangulo`, em que `setLargura` também altera a altura e quebra clientes que contam com lados independentes.

> [!example]- E11. Por que LCOM mede a ausência de coesão (Cap. 5, ex. 15)
> LCOM (*Lack of Cohesion in Methods*) conta os **pares de métodos que não compartilham nenhum atributo** da classe. Quanto **maior** o valor, mais pares de métodos "não conversam" entre si e, portanto, **menos coesa** é a classe. Uma classe perfeitamente coesa tem LCOM = 0. Por isso a métrica mede a falta de coesão.
