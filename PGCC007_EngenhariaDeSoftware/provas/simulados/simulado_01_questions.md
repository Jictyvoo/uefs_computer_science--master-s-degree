# Simulado da Primeira Avaliação

**PGCC007 - Engenharia de Software (2026.2)**
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

> [!info] Regras
> Mesmo formato da [Primeira Avaliação](../prova_01/prova_01_questions.md), cobrindo os caps. 1 (Introdução), 2 (Processos), 3 (Requisitos), 4 (Modelos) e 5 (Princípios de Projeto) de VALENTE, *Engenharia de Software Moderna*. A avaliação é formada por 7 questões dissertativas e deve ser respondida sem nenhum tipo de consulta.
>
> A primeira questão vale 1,6. As outras questões valem 1,4. Assim, o valor total é $1{,}6 + 6 \times 1{,}4 = 10{,}0$.
>
> Depois das 7 questões há uma lista de **questões extras de revisão**, que não entram na nota.

---

## Questão 01 (1,6)

Alguns estudos mostram que os custos com manutenção e evolução podem alcançar 80% ou mais dos custos totais de um sistema de software, durante todo o seu ciclo de vida. Explique por que esse valor é tão alto. Em seguida, descreva os tipos de manutenção de software (**corretiva**, **preventiva**, **adaptativa**, **refactoring** e **evolutiva**), dando um exemplo de cada um.

---

## Questão 02 (1,4)

Explique por que testes podem ser considerados tanto uma atividade de **verificação** como de **validação** de software. Por que testes não conseguem provar a ausência de bugs?

---

## Questão 03 (1,4)

Quais são as principais diferenças entre **Scrum** e **Kanban**? Na sua resposta, explique o que são e para que servem os **limites WIP** (*Work in Progress*).

---

## Questão 04 (1,4)

Qual a diferença entre um **Produto Mínimo Viável (MVP)** e o produto obtido na primeira iteração de um método ágil, como XP ou Scrum? Explique o ciclo **construir-medir-aprender** proposto por Lean Startup.

---

## Questão 05 (1,4)

Explique e discuta os três usos possíveis de UML: (a) UML como *blueprint*; (b) UML como linguagem de programação; (c) UML como esboço (*sketch*). Qual deles é o mais comum em métodos ágeis? Por quê?

---

## Questão 06 (1,4)

Descreva três benefícios da propriedade de projeto chamada **ocultamento de informação** (*information hiding*). Por que o uso de *getters* e *setters* em todos os atributos de uma classe não garante essa propriedade?

---

## Questão 07 (1,4)

Qual princípio de projeto é violado em cada um dos trechos de código abaixo? Como você alteraria cada um para atender ao princípio?

a.

```java
void onclick() {
  num1 = textfield1.value();
  c1 = BD.getConta(num1);
  num2 = textfield2.value();
  c2 = BD.getConta(num2);
  valor = textfield3.value();
  beginTransaction();
  try {
    c1.retira(valor);
    c2.deposita(valor);
    commit();
  }
  catch () {
    rollback();
  }
}
```

b.

```java
void sendMail(ContaBancaria conta, String msg) {
  Cliente cliente = conta.getCliente();
  String endereco = cliente.getMailAddress();
  enviaMail(endereco, msg);
}
```

---

## Questões extras de revisão

Não valem nota. Cobrem tópicos dos caps. 1 a 5 que ficaram de fora das 7 questões principais.

**Cap. 1 - Introdução**

E1. Dê um exemplo de dificuldade **acidental** e explique por que ela não é essencial, segundo Brooks. *(Cap. 1, ex. 1)*

E2. Diferencie requisitos funcionais de requisitos não funcionais. *(Cap. 1, ex. 2)*

**Cap. 2 - Processos**

E3. Qual a principal diferença entre XP e Scrum? *(Cap. 2, ex. 2)*

E4. Times Scrum são ditos **cross-funcionais** e **auto-organizáveis**. Defina esses termos. *(Cap. 2, ex. 3)*

E5. Em Scrum, qual a diferença entre uma **sprint review** e uma **retrospectiva**? *(Cap. 2, ex. 6)*

**Cap. 3 - Requisitos**

E6. Quais são as três partes de uma história de usuário? Responda usando o acrônimo **3C's**. *(Cap. 3, ex. 3)*

E7. No contexto de requisitos, o que significa a expressão ***gold plating***? *(Cap. 3, ex. 7)*

**Cap. 4 - Modelos**

E8. Em diagramas de atividades, qual a diferença entre um nodo de **merge** e um nodo de **join**? *(Cap. 4, ex. 7)*

**Cap. 5 - Princípios de Projeto**

E9. Suponha um programa em que todo o código está implementado no método `main`. Ele tem um problema de coesão ou de acoplamento? Justifique. *(Cap. 5, ex. 7)*

E10. Explique o **Princípio de Substituição de Liskov** com um exemplo de violação.

E11. Por que a métrica LCOM mede a **ausência**, e não a presença, de coesão? *(Cap. 5, ex. 15)*
