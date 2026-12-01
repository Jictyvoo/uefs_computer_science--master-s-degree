# Primeira Avaliação - Respostas

**PGCC007 - Engenharia de Software (2026.2)**
**Programa de Pós-Graduação em Ciência da Computação - UEFS**

> [!info] Como ler este arquivo
> Cada questão traz o enunciado seguido da resposta.
>
> Base teórica: VALENTE, *Engenharia de Software Moderna* (caps. 1 a 5 e 9), com os fichamentos em [`../../fichamentos/`](../../fichamentos/). As questões 06 e 07 são exercícios de fixação do livro sem alteração.

---

## Questão 01 (1,6)

> [!question] Enunciado
> O software apresenta características que o diferenciam de outros produtos de engenharia. São elas: **conformidade**, **complexidade**, **facilidade de mudanças** e **invisibilidade**. Essas características influenciam diretamente o desenvolvimento, a manutenção e a evolução dos sistemas de software. Discuta cada uma dessas quatro características, explicando seu significado e suas implicações para o processo de desenvolvimento de software.

No campo das engenharias, a de software se diferencia e se destaca devido à sua natureza singular. Segundo Brooks, essas diferenças são **dificuldades essenciais**, isto é, inerentes ao próprio software, ao contrário das acidentais, que vêm das ferramentas e tecnologias usadas. Elas podem ser qualificadas nas seguintes características:

**Conformidade:** representa o quanto os softwares precisam se adequar às regras, padrões, leis e outras restrições do ambiente em que operam: legislação, regras de negócio, hardware e interfaces de outros sistemas. Essas regras são definidas por pessoas e mudam a todo momento. Se a lei de recolhimento de impostos muda, por exemplo, espera-se que os sistemas sejam adaptados rapidamente, enquanto uma montadora tem anos para se adequar a uma nova lei ambiental. Por isso, torna-se de suma importância que os requisitos e o planejamento sejam mapeados corretamente e revisitados com frequência, e que o projeto isole essas regras voláteis, visto que o software também é caro de ser desenvolvido e alterado.

**Complexidade:** devido à sua natureza, o software é uma das construções mais complexas que o homem realiza. Não há duas partes iguais, o número de estados possíveis é enorme, e as múltiplas regras associadas ao software a ser desenvolvido podem aumentar em muito seu tamanho e sua complexidade, que cresce de forma não linear: um sistema de folha de pagamentos é muito mais complexo que um sistema de controle de estoque, por exemplo. Isso dificulta a comunicação entre o time, as estimativas e a localização de defeitos, e é o motivo de existirem princípios de projeto como abstração, ocultamento de informação, alta coesão e baixo acoplamento.

**Facilidade de mudanças:** assim como algumas leis e necessidades da sociedade são dinâmicas e mutáveis, o software também está sob pressão constante para mudar. Ao invés de termos hardwares específicos que são incapazes de mudar, necessitando sua completa substituição, um software é altamente mutável, e espera-se que ele incorpore novas funcionalidades e acompanhe mudanças de requisitos enquanto se mantém em evolução. Quanto mais bem-sucedido o sistema, mais pedidos de mudança ele recebe. Por isso, a maior parte do custo de um software está na manutenção e evolução, o que exige processos iterativos, um projeto preparado para mudanças e testes de regressão.

**Invisibilidade:** diferentemente de outras engenharias, onde o produto é facilmente visível, o software se caracteriza como mais abstrato: não é tocável e seu comportamento é invisível, tudo que está sendo executado não é visível ao usuário. Por isso, é difícil visualizar o seu tamanho e, consequentemente, estimar o esforço, o prazo e o custo de construí-lo, além de ser difícil comunicar a sua estrutura (daí o uso de modelos, como os diagramas UML). Hoje existem abordagens que tentam mitigar isso, como observabilidade com logs, métricas e tracing, o que acaba confirmando essa característica intrínseca dos softwares.

---

## Questão 02 (1,4)

> [!question] Enunciado
> *Refactoring* é normalmente definido como uma transformação de código que preserva comportamento. Qual o significado da expressão *preservar comportamento*? Na prática, qual restrição ela impõe a uma operação de refactoring?

Durante o processo de desenvolvimento de um software, bem como em sua manutenção, é comum que o código tenha sido feito de tal maneira que acaba por dificultar (ou até mesmo impedir) suas futuras evoluções e manutenções. Para diminuir essa dificuldade, geralmente busca-se uma melhoria da manutenibilidade (legibilidade, modularidade, testabilidade) através da chamada refatoração.

Uma refatoração busca alterar o formato do código, seja dividindo um arquivo muito grande em outros menores, seja criando funções menores a partir de uma maior, seja criando novas abstrações para uso. Muitas vezes a refatoração pode mexer muito no código, e torna-se de suma importância preservar o comportamento antigo (mesmo com bugs), ou seja, o sistema deve produzir as mesmas saídas e efeitos para as mesmas entradas, pois isso evita erros e problemas inesperados novos. Além disso, separar a refatoração de mudanças funcionais facilita rastrear (a partir das versões do código) a origem de um problema e enxergá-lo de forma mais clara. Podemos realizar uma refatoração também com o intuito de facilitar futuras correções de problemas.

Na prática, isso impõe que a refatoração não adicione funcionalidades nem corrija bugs, e que os testes continuem passando antes e depois de cada passo.

---

## Questão 03 (1,4)

> [!question] Enunciado
> O que são e para que servem *story points*?

Story points são uma forma relativa de metrificar a complexidade e o esforço necessários para a realização de uma tarefa (história), em vez de horas. Usualmente, os times usam uma escala Fibonacci para definir esses pontos em ritos dos times; então, uma história com 5 story points necessita de mais esforço do que uma de 3 pontos. Com eles também se mede a velocidade do time (story points entregues por iteração), usada para planejar quantas histórias cabem em cada iteração.

---

## Questão 04 (1,4)

> [!question] Enunciado
> Em Engenharia de Software, *anti-patterns* são soluções não recomendadas para um certo problema. Escreva pelo menos quatro anti-patterns para histórias de usuário. Em outras palavras, descreva formatos de histórias que não são recomendados ou que não possuem propriedades recomendáveis.

Boas histórias seguem o critério INVEST (independentes, negociáveis, valiosas, estimáveis, pequenas e testáveis). Os anti-patterns abaixo violam essas propriedades:

1. Uma história muito geral e abrangente (um épico), que não delimita o escopo da história apropriadamente e não pode ser estimada nem caber em um sprint (viola *Small* e *Estimable*).
2. Histórias dependentes entre si, que só podem ser implementadas em uma ordem fixa (viola *Independent*).
3. Uma história que não traz os critérios de aceite para o usuário final, como "o cliente não deve esperar muito para ter sua compra confirmada" (viola *Testable*).
4. Uma história que não é validada com os POs, adicionada sem validar se agrega valor ao cliente, como uma história técnica do tipo "usar React no front-end" (viola *Valuable*).

---

## Questão 05 (1,4)

> [!question] Enunciado
> Descreva cenários de uso de diagramas de classes UML como instrumento de:
>
> a. Engenharia Reversa
>
> b. Engenharia Avante (*Forward Engineering*)

Nos dois casos, o diagrama de classes é usado como **esboço**: um diagrama leve e parcial, muitas vezes desenhado num quadro, com apenas as classes e relações que interessam à discussão. O que muda é a direção entre o código e o diagrama.

**(a) Engenharia Reversa: quando o sistema já está pronto.** Parte-se do código existente para desenhar o diagrama, com o objetivo de analisar e explicar uma funcionalidade já implementada. Pensando em classes Java e seus objetos, o diagrama dá uma visão melhor da estrutura do sistema: como cada classe interage e quais são seus principais campos e comportamentos. Cenários: um desenvolvedor experiente desenha as principais classes de um módulo para explicar a um recém-contratado como ele funciona; antes de alterar um sistema legado sem documentação, reconstrói-se a estrutura de classes do trecho afetado para avaliar o impacto da mudança; antes de um refactoring, o diagrama revela acoplamentos excessivos e classes com responsabilidades demais.

**(b) Engenharia Avante: quando ainda não temos o sistema.** O diagrama vem antes do código e serve para discutir e comparar alternativas de projeto antes de implementar. Cenários: no início de uma história do sprint, o time esboça no quadro as classes que deverão ser criadas e seus relacionamentos, para validar a proposta antes de começar a codificar; ao escolher entre duas soluções (por exemplo, herança ou composição, ou aplicar ou não um padrão de projeto), desenham-se as duas para comparar. Assim, problemas e melhores práticas já podem ser observados durante a diagramação, quando ainda é barato mudar.

---

## Questão 06 (1,4)

> [!question] Enunciado
> É possível que uma classe A esteja acoplada a uma classe B sem ter uma referência para B em seu código? Se sim, esse acoplamento será aceitável ou ruim? Por quê?

*Origem: Cap. 5, exercício 6.*

Sim, é possível que uma classe "A" esteja acoplada a uma classe "B" sem referenciá-la. Isso se dá pelo **acoplamento evolutivo (ou lógico)**: mudanças em B se propagam para A, mesmo que A não declare nenhuma variável, parâmetro ou atributo do tipo B. Acontece quando as duas se comunicam por um meio compartilhado em vez da interface pública de B, por exemplo quando B grava um valor em um arquivo que A lê, quando A acessa diretamente o banco de dados de B ou quando ambas usam uma mesma variável global. Se o desenvolvedor de B mudar o formato do arquivo (gravar `long` em vez de `int`, por exemplo), A quebra, e ele pode nem saber que A existe.

Esse acoplamento é ruim, porque a dependência não é mediada por uma interface estável: é implícita, não aparece no código e o compilador não a detecta, o que exige assim um alto grau de esforço para a manutenção. A solução é torná-la explícita, fazendo A chamar um método público de B (por exemplo, `b.getTotal()`), o que transforma o acoplamento em estrutural e aceitável.

---

## Questão 07 (1,4)

> [!question] Enunciado
> *Classitis* é o nome dado por John Ousterhout à proliferação de pequenas classes em um sistema. Segundo ele, classitis pode resultar em classes que individualmente são simples, mas que aumentam a complexidade total de um sistema. Usando os conceitos de acoplamento e coesão, como podemos explicar esta situação?

*Origem: Cap. 5, exercício 3.*

Apesar de a abordagem "dividir para conquistar" ser amplamente usada e facilitar o entendimento e a manutenção, quando ela é feita em excesso surgem problemas nessas mesmas vertentes de entendimento e manutenção. Quanto mais classes são criadas, maior o acoplamento entre elas: uma funcionalidade que antes estava em uma classe passa a exigir que várias colaborem, com mais interfaces e dependências que o cliente precisa conhecer e combinar. Isso também dificulta a coesão do sistema como um todo: cada classe pequena é coesa isoladamente, mas um mesmo conceito fica espalhado por várias delas, e para entendê-lo ou alterá-lo é preciso navegar por todas. São classes "rasas", cuja interface é quase do tamanho do que elas escondem. Um exemplo é o `java.io`, em que ler um arquivo com buffer exige combinar `FileInputStream`, `BufferedInputStream` e `ObjectInputStream`.
