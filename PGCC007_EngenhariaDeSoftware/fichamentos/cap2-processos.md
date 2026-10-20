# Fichamento - Cap. 2: Processos

- **Obra:** VALENTE, Marco Tulio. *Engenharia de Software Moderna: Princípios e Práticas para Desenvolvimento de Software com Produtividade*. 2020. Cap. 2 (versão HTML, engsoftmoderna.info).
- **Epígrafe:** "In software development, perfect is a verb, not an adjective. [...] You can, however, perfect your process, your design, and your stories." - Kent Beck.
- **Estrutura:** 2.1 Importância de Processos · 2.2 Manifesto Ágil · 2.3 Extreme Programming · 2.4 Scrum · 2.5 Kanban · 2.6 Quando Não Usar Métodos Ágeis · 2.7 Outros Métodos Iterativos (Espiral, UP/RUP).

## Ideia central

Software é desenvolvido em **equipes**, e equipes precisam de um **processo** (conjunto de passos, tarefas, eventos e práticas). O capítulo explica por que o Waterfall falhou (CHAOS Report), apresenta o Manifesto Ágil e detalha três métodos ágeis: **XP** (valores, princípios e práticas de processo, de programação e de gerenciamento), **Scrum** (papéis, artefatos e eventos para gerenciamento de projetos) e **Kanban** (quadro, limites WIP, Lei de Little). Também discute quando práticas ágeis não se aplicam e os métodos iterativos de transição (Espiral e UP).

## Resumo por seção

### 2.1 Importância de Processos

- Analogia com a fábrica de carros: software também segue um processo, embora menos mecânico e mais intelectual.
- Crítica comum ("qual processo Torvalds/Knuth usaram?") não se aplica: Linux (no início) e TeX foram projetos individuais, com processo pessoal. Sistemas modernos são complexos demais para "heróis" e são desenvolvidos em **equipes**.
- Processos são o instrumento das empresas para coordenar, motivar, organizar e avaliar desenvolvedores, garantindo produtos alinhados ao negócio; e ajudam os desenvolvedores a saber o que se espera deles.

### 2.2 Manifesto Ágil

- Waterfall (anos 70) era natural: espelhava engenharias tradicionais (sequenciais, planejamento e documentação detalhados). Após ~uma década, percebeu-se que software é diferente: cronogramas e orçamentos estourados, projetos cancelados.
- **CHAOS Report (Standish Group, 1994):** >55% dos projetos estouravam prazos entre 51% e 200%; ≥12% acima de 200%; quase 40% estouravam o orçamento entre 51% e 200%.
- **Snowbird, Utah, 2001:** requisitos de software mudam mais que os de um avião ou ponte; clientes não sabem precisamente o que querem; documentos do Waterfall ficavam obsoletos (mudanças iam só para o código).
- **Manifesto Ágil**: valorizamos: **Indivíduos e interações** > processos e ferramentas; **Software em funcionamento** > documentação abrangente; **Colaboração com o cliente** > negociação de contratos; **Resposta a mudanças** > seguir um plano.
- Característica principal: **ciclos curtos e iterativos** (~1 mês ou menos); cada **iteração** gera um incremento validado pelo cliente; começa-se pelo mais urgente ("para ontem"). Termina quando o cliente decide que os requisitos estão implementados.
- Cuidado com a figura: iteração não é um mini-waterfall; nem todo incremento vai para produção (depende de riscos, servidores, marketing, manuais, treinamento).
- Outras características: **menor ênfase em documentação**; **menor ênfase em planos detalhados** (avançar com informação imperfeita); **inexistência de fase dedicada a design** (*big design up front*); **times pequenos** (≈ dezena; "duas pizzas", Bezos); práticas como **programação em pares, testes automatizados, integração contínua**. Logo, são **processos leves**.
- Métodos estudados: **XP** (Kent Beck, 1999; 2ª ed. 2004), **Scrum** (Sutherland & Schwaber, 1995), **Kanban** (Toyota, anos 50; adaptado para software nos últimos 10 anos). Todos têm origem anterior ao Manifesto (ao menos na 1ª versão), mas Kanban só foi aplicado a software em 2004.
- Aprofundamento (terminologia): **processo** = conjunto de passos usados para construir software (sempre existe, mesmo que caótico); **método** = define/especifica um processo (XP, Scrum, Kanban são métodos); **metodologia** = em sentido estrito, "ramo da lógica que se ocupa dos métodos das diferentes ciências" (Houaiss); pode ser sinônimo de método, mas o livro evita o termo e usa sempre *método*.
- Aviso: todo método é um conjunto de recomendações; organizações adaptam, e não há duas que sigam exatamente o mesmo processo.
- Mundo Real: Stack Overflow 2018 (57 mil respostas): Scrum 63%, Kanban 36%, XP 16%, Waterfall 15%.

### 2.3 Extreme Programming (XP)

- Método leve para software com requisitos vagos/sujeitos a mudanças (sistemas comerciais). Não prescritivo: definido por **valores**, **princípios** e **práticas**. Quem não adota o modelo mental (valores e princípios) não deve adotar as práticas.

#### 2.3.1 Valores
**Comunicação**, **simplicidade** e **feedback** (os três principais; universais, para a vida em sociedade), mais **coragem**, **respeito** e **qualidade de vida**. Feedback controla riscos (requisitos, tecnologia, equipe, mundo mudam). Brooks: "Planeje-se para jogar fora partes de seu sistema, pois você fará isso."

#### 2.3.2 Princípios (a "ponte" entre valores abstratos e práticas concretas)
- **Humanidade**: o principal recurso são as pessoas (*peopleware*, Tom DeMarco).
- **Economicidade**: software é caro; quem paga espera resultados; "software não é obra de arte".
- **Benefícios mútuos**: decisões devem beneficiar vários stakeholders (ex.: testes ajudam quem escreve e quem mantém; "todo negócio tem que ser bom para os dois lados").
- **Melhorias contínuas**: nenhum processo é perfeito; design incremental; reservar tempo para refletir sobre as práticas.
- **Falhas acontecem**: bugs, funcionalidades sem interesse, RNFs não atendidos fazem parte do jogo; não devem ser acobertados nem usados para punir.
- **Baby steps**: progresso pequeno, seguro e validado (também em testes, integração diária, refatorações pequenas).
- **Responsabilidade pessoal** (*accepted responsibility*): responsabilidade não se transfere sem aceitação; quem implementa a história a testa e mantém.
- Mundo Real: projeto **C3** (Chrysler Comprehensive Compensation), reiniciado em 1996 sob Kent Beck, com Martin Fowler como consultor; foi o berço do XP.

#### 2.3.3 Práticas sobre o Processo de Desenvolvimento
- **Representante dos clientes** no time (entende o domínio) escreve **histórias de usuário**: 2 ou 3 sentenças, em cartões, na linguagem do cliente; são um "lembrete" para detalhamento verbal. Ex.: "Postar Pergunta" (sistema tipo Stack Overflow).
- Desenvolvedores estimam em **story points** (ordem relativa; escala Fibonacci 1, 2, 3, 5, 8, 13; "8 equivale a um 5 mais um 3?"). Aprofundamento: **Planning Poker**: o representante lê a história e os devs tiram dúvidas; cada dev estima sozinho e todos mostram o cartão (1, 2, 3, 5...) ao mesmo tempo; com consenso, a estimativa vale; sem consenso, quem deu as estimativas mais discrepantes explica o motivo e vota-se de novo até haver consenso.
- **Iterações** (1-3 semanas, duração fixa) formam **releases** (2-3 meses). **Velocidade** = story points por iteração. Horizonte de planejamento = uma release (o representante escreve histórias para pelo menos uma release). Aviso: *release* em XP ≠ release de gerência de configuração (não precisa entrar em produção).
- Para começar: duração da iteração, nº de iterações por release, histórias, estimativas, velocidade. O representante **prioriza** as histórias respeitando a velocidade → **planejamento de releases** (*planning game*). Exemplo: 8 histórias, releases de 2 iterações, velocidade 21: Iteração 1 = Cadastrar usuário 8 + Postar perguntas 5 + Postar respostas 3 + Tela de abertura 5 = 21; Iteração 2 = Gamificar 5 + Pesquisar 8 + Tags 5 + Comentar 3 = 21 (com velocidade 25, nenhuma iteração pode somar mais de 25).
- Dois pontos: histórias representam funcionalidades (desenvolvimento dirigido por funcionalidades); desenvolvedores não opinam sobre a ordem, que é decisão do representante.
- **Planejamento da iteração**: time decompõe histórias em **tarefas** (atividades de programação de alguns dias; ex.: projetar interface Web, instalar BD, camada de acesso a dados...). Hierarquia: releases (meses) → iterações (semanas) → tarefas (dias). Definidas as tarefas, o **time** decide qual dev fica com cada uma.
- Iteração termina quando todas as histórias estão implementadas **e validadas** pelo representante.
- **Folgas (slacks)**: tarefas adiáveis (estudar tecnologia, curso, documentação, projeto paralelo; ex.: 20% do Google). Objetivos: buffer de segurança e descanso.
- **FAQ:** duração ideal (1 semana = feedback rápido mas exige mais do cliente; 1 mês = mais tranquilo, feedback lento; compromisso: 2-3 semanas; ou experimentar). Representante: escreve as histórias no início da release, valida-as no fim de cada iteração e, durante a iteração, fica **fisicamente** disponível para tirar dúvidas. Perfis de representante: funcionário do departamento cliente (desenvolvimento interno); funcionário da contratante que será usuário (terceirizado); alguém de marketing/vendas/negócios ou o dono (produto para público externo), chamado **user proxy**; "próximo do problema, distante da solução"; recomenda-se evitar que seja um desenvolvedor ou gerente de projeto. Velocidade: sem bala de prata, calibrar com experiência. Histórias não incluem infraestrutura (o representante é leigo); histórias ligam-se a **requisitos funcionais**; as tarefas derivadas podem ser funcionais, **não-funcionais** ou **técnicas** (instalar BD, servidor, framework). Se X depende de Y mas o cliente priorizou X: respeitar e contornar (ex.: perguntas fixas para implementar "postar respostas"). Projeto termina quando o representante decide que basta.

#### 2.3.4 Práticas de Programação
Contexto: fim da hierarquia analista (UML, prestígio) × programador; XP valoriza código desde as primeiras semanas. O nome vem das práticas de programação inovadoras do fim dos anos 90; a maioria (pares, testes, TDD, build, IC) hoje é "praticamente obrigatória", mesmo em projetos não ágeis.
- **Design incremental**: sem *Big Design Up Front* (BDUF); design contínuo, guiado por simplicidade; lemas "faça a coisa mais simples que possa funcionar" e **YAGNI** ("you aren't going to need it"). Riscos do BDUF: supervalorizar requisitos que depois se mostram menos importantes, subvalorizar outros que ganham protagonismo, e novos requisitos que deixam o design inicial desatualizado. Times experientes já têm uma aproximação do design na 1ª iteração; pode-se criar tarefa técnica de design. Só funciona com **refactoring** contínuo.
- **Programação em pares**: toda tarefa de codificação (história, teste, correção de bug) feita por dois devs, no mesmo teclado e monitor: **líder** (*driver*) e **navegador** (revisor; nome vem dos ralis). Vantagens: qualidade, disseminação de conhecimento (ninguém "preso" sem férias), treinamento. Custos: dois para uma tarefa; desconforto emocional/cognitivo → trocar pares **e papéis** (líder ↔ navegador) a cada sessão (ex.: 50 min + 10 de pausa). Mundo Real (Microsoft Research, Begel & Nagappan, 2008, 106 devs): quase 65% dizem que funciona; benefícios: menos bugs 62%, código melhor 45%, disseminação 40%, aprendizado 40%; custo é o principal problema (75%); par ideal: habilidades complementares (38%). Alternativa moderna: **revisão de código** offline e assíncrona.
- **Propriedade coletiva do código**: qualquer um pode modificar qualquer parte, sem pedir autorização.
- **Testes automatizados**: testes manuais são caros e não podem ser repetidos a todo momento; programas-teste para unidades (métodos). Prosperou com os frameworks xUnit (JUnit, Beck & Gamma, 1997).
- **TDD** (*test-first programming*): escrever o teste antes do código. Motivações: não deixar testes "para amanhã"; o dev se coloca como cliente do método, pensando primeiro na interface.
- **Build automatizado**: build = gerar versão executável (compilar, linkeditar, empacotar WAR/JAR) **incluindo execução dos testes**; ferramentas Make, Ant, Maven, Gradle, Rake, MSBuild. Deve ser automático e rápido (limite sugerido: 10 min).
- **Integração contínua**: com VCS (git): *pull* → trabalho → *push* (= **integração**); alterações concorrentes geram **conflito** (resolução manual; "x = 10 ou 20?"); muitos conflitos = **integration hell**. Solução: integrar sempre, se possível todo dia; é impossível evitar todos os conflitos; a IC reduz seu **número e tamanho**. **Serviço de integração contínua** (Jenkins, TravisCI, CircleCI) faz build e roda testes antes de integrar; roda como plugin do GitHub (grátis para repositórios públicos).
- Mundo Real (Laurie Williams, 2010, 326 devs): práticas mais essenciais (4,5/5): integração contínua, iterações curtas (<30 dias) e *done criteria*; menos: planning poker (3,1) e programação em pares (3,3).

#### 2.3.5 Práticas de Gerenciamento de Projetos
- **Ambiente de trabalho**: time pequeno (<10), dedicado (não fracionado), mesma sala, espaço informativo (cartazes com estado das histórias), jornadas sustentáveis (~40 h, mesmo na véspera de entregas); jornadas longas prejudicam a saúde física e mental e aumentam a rotatividade.
- **Contratos com escopo aberto**: escopo fechado (requisitos, preço e prazo fixos) é arriscado: requisitos mudam, contratada entrega com problemas para evitar multas. Escopo aberto: pagamento por hora, time alocado, cliente define e valida histórias, contrato renovável/rescindível. Alinhado a "colaboração com o cliente > negociação de contratos".
- **Métricas de processo**: número de bugs em produção (poucos por ano) e tempo até os primeiros resultados financeiros (~1 ano).

### 2.4 Scrum

- Método ágil, iterativo e incremental para **gerenciamento de projetos** (Sutherland & Schwaber, 1995); o mais usado; indústria de livros, cursos, certificações.
- **Diferença principal para XP:** XP é exclusivo para software e inclui práticas de programação; Scrum serve a qualquer projeto (ex.: escrita do livro) e **não propõe práticas de programação**. É o método ágil melhor definido: **papéis**, **artefatos** e **eventos**.
- **Papéis:** Dono do Produto, Scrum Master, Desenvolvedor. **Artefatos:** Backlog do Produto, Backlog do Sprint, Quadro Scrum, Gráfico de Burndown. **Eventos:** Planejamento do Sprint, Sprint, Reuniões Diárias, Revisão do Sprint, Retrospectiva. Principais: os dois backlogs (artefatos) e o sprint e seu planejamento (eventos).

#### 2.4.1 Papéis
Time = **Dono do Produto** (PO) + **Scrum Master** + 3 a 9 desenvolvedores.
- **Dono do Produto**: mesmo papel do representante dos clientes em XP; detém a visão do produto, maximiza o retorno do investimento, escreve e prioriza histórias, sempre disponível.
- **Scrum Master**: papel exclusivo de Scrum: especialista no método, garante que as regras sejam seguidas, treina o time, facilitador e **removedor de impedimentos** (ex.: servidor de BD com discos defeituosos). Não é gerente de projeto nem líder: todos têm o mesmo nível hierárquico.
- Times **cross-funcionais** (ou multidisciplinares) incluem, além do PO e do SM, todos os especialistas necessários (front-end, back-end, BD, interfaces) **para não depender de membros externos**; tomam as decisões técnicas (linguagem, arquitetura, frameworks) e estimam histórias em story points.

#### 2.4.2 Principais Artefatos e Eventos
- **Backlog do Produto**: lista de histórias (e outros itens) ordenada por prioridade; dinâmico; mantido pelo PO (daí o nome "dono").
- **Sprint**: iteração de até 1 mês; entrega produto com valor tangível, **potencialmente pronto para produção** (*potentially shippable*).
- **Planejamento do Sprint**: evento que **marca o início** do sprint; reunião em duas partes: (1) comandada pelo PO: ele propõe histórias, time avalia se tem **velocidade**; (2) comandada pelos devs: quebram histórias em tarefas e estimam duração (PO presente para dúvidas; histórias podem ser canceladas).
- **Backlog do Sprint**: lista de tarefas com durações; dinâmico (tarefas surgem/somem, estimativas mudam), mas o **objetivo do sprint** (*sprint goal*, as histórias selecionadas) **não muda**. Scrum adapta-se a mudanças **entre** sprints.
- Times **auto-organizáveis**: decidem como e por quem as histórias serão implementadas.
- **Quadro Scrum** (*Scrum Board*): tarefas *a fazer / em andamento / (em teste) / finalizadas*, na parede.
- **Critérios de conclusão (*done*)**: combinados e conhecidos por todos (ex.: testes de unidade passando, revisão de código, integração no repositório); evitam tarefas "concluídas" com código ruim.
- **Gráfico de Burndown**: horas restantes por dia do sprint; curva declinante até zero.

#### 2.4.3 Outros Eventos
- **Reuniões Diárias** (*daily scrum*, *standup*): 15 min, em pé; três perguntas: o que fiz ontem, o que farei hoje, há impedimento? Melhora a comunicação (ex.: dois devs descobrem que vão mexer no mesmo código).
- **Revisão do Sprint** (*Sprint Review*): demonstração ao vivo para PO e stakeholders; histórias aprovadas ou devolvidas ao Backlog do Produto (assim como as não concluídas).
- **Retrospectiva**: **última** atividade do sprint; reflexão do time sobre processo, pessoas, relacionamentos e ferramentas (ex.: combinar pontualidade nas diárias); não é para "lavar roupa suja"; conflitos pessoais vão para conversas em particular ou com gerentes.
- **Time-box**: todo evento tem duração fixa (cria fluxo contínuo, compromisso e foco). Os máximos da tabela valem para sprints de 1 mês; para sprints mais curtos, o texto sugere limites menores nos eventos com duração máxima, sem fixar uma proporção:

| Evento | Time-box |
|--------|----------|
| Planejamento do Sprint | máximo de 8 horas |
| Sprint | menos de 1 mês |
| Reunião Diária | 15 minutos |
| Revisão do Sprint | máximo de 4 horas |
| Retrospectiva | máximo de 3 horas |

#### 2.4.4 Exemplo: escrita do livro
Capítulos = Backlog do Produto; capítulo = sprint (~2 meses); seções = tarefas; capítulo lançado publicamente ao final para feedback (evita "Waterfall" de dois anos sem feedback). *Done* = leitura e revisão completa pelo autor; só depois o capítulo é divulgado ao grupo de pesquisa (DCC/UFMG).

#### 2.4.5 FAQ
- **Scrum** não é sigla: referência à formação do rugby.
- **Squad** = sinônimo de time ágil (Spotify); **tribo** = conjunto de squads.
- PO não pode ser comitê (gera produtos lotados de funcionalidades); mas faz a ponte com outros usuários especialistas.
- Scrum Master em tempo integral: idealmente; em times maduros pode atender mais de um time ou ser acumulado por um dev, mas nunca pelo PO (o SM acompanha o PO).
- SM não precisa de diploma em Computação (não resolve problemas técnicos); há certificações.
- Backlog do Produto também recebe bugs complexos e melhorias.
- **Existem gerentes:** contratar/alocar membros, definir objetivos e responsabilidades dos times (qual sistema desenvolver), RH, avaliar se os resultados geram valor.

### 2.5 Kanban

- *Kanban* = "cartão visual/de sinalização"; produção *just-in-time* da Toyota (anos 50) = Sistema de Produção da Toyota (TPS) = manufatura *lean*. Em software: Microsoft, 2004, David Anderson ("ritmo sustentável, eliminando desperdício, entregando valor com frequência, cultura de melhorias contínuas").
- **Comparação com Scrum:** mais simples: sem eventos (nem sprints), sem papéis fixos, sem artefatos, exceto o **Quadro Kanban**, que inclui o backlog.
- **Quadro Kanban:** 1ª coluna = backlog (histórias escritas pelos usuários); demais colunas = passos (ex.: Especificação, Implementação, Revisão de Código), cada um com subcolunas **em execução / concluídas**. Itens concluídos esperam ser **puxados** para o próximo passo → sistema ***pull***. Especificação transforma histórias (H) em tarefas (T). Times **auto-organizáveis** (decidem qual tarefa puxar para o próximo passo) e **cross-funcionais** (têm membros capazes de realizar todos os passos do quadro).
- Métodos de gestão buscam ritmo sustentável evitando dois extremos: (1) time ocioso e (2) time sobrecarregado; os limites WIP atacam o extremo (2).
- **Limites WIP** (*Work in Progress*): máximo de cartões por passo (somando em andamento + concluídos; no último passo, só a 1ª subcoluna). No passo Especificação contam-se histórias (linhas de tarefas da mesma história). Objetivo: evitar sobrecarga (qualidade cai quando se assume demais) e servir de "trava" para recusar trabalho empurrado por gerentes.
- Regras de movimentação (exemplo com WIP 2/5/3): H3 não pode entrar em Especificação (2/2); uma das tarefas T8-T12 **pode** ir para Implementação (4/5); tarefas em implementação podem ser concluídas sem alterar o WIP; a revisão de T3 pode terminar.

#### 2.5.1 Calculando os limites WIP (adaptação de Eric Brechner)
1. Estimar o **lead time (LT)** de cada passo (tempo de uma tarefa **média** no passo, **incluindo fila**). Ex.: especificação 5 d, implementação 12 d, revisão 6 d.
2. Estimar o **throughput (TP)** do passo mais lento, isto é, com maior LT, em geral a Implementação (tarefas/dia). Ex.: 8 tarefas/mês ÷ 21 dias úteis = 0,38/dia.
3. **WIP(passo) = TP × LT(passo)**: 0,38×5 = 1,9 → 2; 0,38×12 = 4,57 → 5; 0,38×6 = 2,29 → 3 (arredondar para cima). Brechner sugere +50% de margem.
- Cada método tem seu recurso para fluxo sustentável: Kanban = WIP; Scrum = sprints com time-box e objetivo imutável; Waterfall = fase detalhada de requisitos.

#### 2.5.2 Lei de Little
Teoria de Filas: itens no sistema = taxa de chegada × tempo no sistema → **WIP = TP × LT**.

#### 2.5.3 FAQ
Sem lista fixa de papéis (time/organização definem). Não define priorização (pode ter PO ou priorização externa). Eventos Scrum (diárias, revisões, retrospectivas) são permitidos, não prescritos. Quadro físico é recomendado (visualização do trabalho); software pode ser backup para gerentes.

### 2.6 Quando Não Usar Métodos Ágeis?

Não há bala de prata, e não há resposta por área (sistemas de qualquer área se beneficiam de algumas práticas ágeis); responde-se por **prática**:
- **Design incremental**: não, se o time não tem visão inicial do design, domínio novo/complexo ou custo de mudança muito alto → fase inicial de design.
- **Histórias do usuário**: não, se é importante especificação detalhada no início (área totalmente nova para o time).
- **Envolvimento do cliente**: desnecessário se requisitos são estáveis e conhecidos (ex.: compilador de linguagem consolidada).
- **Documentação leve**: não, em domínios com certificação externa (médico, transporte: falhas matam).
- **Times auto-organizáveis**: trabalham sem interferência no time-box e não prestam contas diárias a gerentes; por isso são incompatíveis com culturas hierárquicas e de controle rígido.
- **Contratos com escopo aberto**: organizações sem experiência ágil ou referências podem não se sentir seguras.
- Duas práticas ágeis quase universais hoje: **times pequenos** (o esforço de sincronização cresce muito com dezenas de membros) e **iterações** (mesmo de 2-3 meses).

### 2.7 Outros Métodos Iterativos (transição Waterfall → ágil)

- Linha do tempo: Waterfall dominou os anos 70-80; os ágeis surgiram nos anos 90 e ganharam popularidade no fim dos anos 2000.
- Iterações de meses; preservam ênfase em documentação e fases iniciais de requisitos e design.
- **Modelo em Espiral** (Barry Boehm, 1986): cada volta tem 4 etapas: (1) objetivos e restrições; (2) avaliação de alternativas e **análise de riscos** (ex.: comprar em vez de desenvolver); (3) desenvolvimento e testes (ex.: Waterfall) com protótipo; (4) planejar próxima iteração ou parar. Iterações de 6 a 24 meses.
- **Processo Unificado (UP)** (fim dos anos 90) / **RUP** (Rational, comprada pela IBM em 2003): vinculado a **UML** (proposta pelo mesmo grupo) e a **ferramentas CASE**, que a Rational também vendia (*Computer-Aided Software Engineering*, análogas a CAD; ex.: ArgoUML). Fases: **Inception** (viabilidade, orçamento, riscos, escopo; *business case*), **Elaboração** (requisitos via casos de uso, arquitetura, plano; riscos mitigados), **Construção** (projeto detalhado, implementação, testes; sistema funcional com manuais), **Transição** (produção: backup, migração de legados, treinamento). Iterações dentro de cada fase e repetição do ciclo. **Disciplinas** (modelagem de negócios, requisitos, análise e design, implementação, testes, implantação) ocorrem em qualquer fase com intensidades diferentes (ex.: modelagem de negócio concentrada em Inception/Elaboração; implementação em Construção).

## Conceitos e termos em destaque

| Termo | Definição resumida | Seção |
|-------|--------------------|-------|
| Processo / método / metodologia | Passos para construir software / especificação de um processo / termo evitado | 2.1, 2.2 |
| Equipes | Sistemas modernos exigem times, não heróis | 2.1 |
| Manifesto Ágil (4 valores) | Indivíduos e interações; software funcionando; colaboração com o cliente; resposta a mudanças | 2.2 |
| Ciclos curtos e iterativos; iteração | Característica principal dos processos ágeis | 2.2 |
| Processos leves | Poucas prescrições e documentos | 2.2 |
| XP, Scrum, Kanban | Os três métodos ágeis estudados | 2.2 |
| Valores / princípios / práticas | Os três níveis de definição do XP | 2.3 |
| Comunicação, simplicidade, feedback, coragem, respeito, qualidade de vida | Valores XP | 2.3.1 |
| Humanidade, economicidade, benefícios mútuos, melhorias contínuas, falhas acontecem, baby steps, responsabilidade pessoal | Princípios XP | 2.3.2 |
| Representante dos clientes; histórias de usuário | Cliente no time; requisitos em 2-3 sentenças | 2.3.3 |
| Story points; Planning Poker | Unidade relativa de estimativa; técnica de estimativa por consenso | 2.3.3 |
| Iterações; releases; velocidade | Semanas; meses; story points por iteração | 2.3.3 |
| Planejamento de releases (planning game); planejamento da iteração | Alocar histórias; quebrar em tarefas | 2.3.3 |
| Folgas (slacks) | Tarefas adiáveis como buffer | 2.3.3 |
| User proxy | Representante interno quando o cliente é externo | 2.3.3 |
| Design incremental; refactoring; YAGNI | Sem BDUF | 2.3.4 |
| Programação em pares; líder (driver); navegador | Dois devs, um teclado | 2.3.4 |
| Revisão de código | Alternativa assíncrona | 2.3.4 |
| Propriedade coletiva do código | Qualquer um altera qualquer parte | 2.3.4 |
| Testes automatizados; TDD | Testes como programas; testes antes do código | 2.3.4 |
| Build automatizado | Compilar + empacotar + testar, sem intervenção, <10 min | 2.3.4 |
| Integração; conflito; integration hell; integração contínua; serviço de integração contínua | Push ao VCS; alterações concorrentes; integrar diariamente; build+testes automáticos | 2.3.4 |
| Ambiente de trabalho; contratos com escopo aberto; métricas de processo | Práticas de gerenciamento XP | 2.3.5 |
| Papéis, artefatos, eventos | Estrutura do Scrum | 2.4 |
| Dono do Produto; Scrum Master; cross-funcional; auto-organizável | Papéis e propriedades dos times | 2.4.1-2.4.2 |
| Backlog do Produto; Sprint; Planejamento do Sprint; Backlog do Sprint; objetivo do sprint; velocidade | Artefatos/eventos centrais | 2.4.2 |
| Quadro Scrum; Gráfico de Burndown | Artefatos visuais | 2.4.2 |
| Reuniões Diárias (em pé); Revisão do Sprint; Retrospectiva; time-box | Demais eventos e sua duração fixa | 2.4.3 |
| Quadro Kanban; sistema pull; Limites WIP | Único artefato; puxar tarefas; limite por passo | 2.5 |
| Lead time (LT); throughput (TP); WIP = TP × LT; Lei de Little | Cálculo dos limites | 2.5.1-2.5.2 |
| Modelo em Espiral; Processo Unificado (UP); RUP; ferramentas CASE; Inception, Elaboração, Construção, Transição | Métodos iterativos de transição | 2.7 |

## Citações para guardar

- "Planeje-se para jogar fora partes de seu sistema, pois você fará isso." - Brooks (2.3.1)
- "Todo negócio tem que ser bom para os dois lados." (benefícios mútuos, 2.3.2)
- "Faça a coisa mais simples que possa funcionar" / YAGNI (2.3.4)
- Scrum Guide: "o coração do método Scrum é um sprint, que tem um time-box de um mês ou menos..." (2.4.3)

## Exercícios de fixação

| Q | Seção | Resposta resumida |
|---|-------|-------------------|
| 1 | 2.3.5 | Contratos com **escopo aberto**: pagamento por hora trabalhada, a contratada aloca um time dedicado que usa as práticas de XP, o cliente escreve e valida as histórias a cada iteração, e o contrato é renovável/rescindível após alguns meses. O escopo fechado (requisitos da contratante; preço e prazo da contratada) é arriscado: requisitos mudam, o cliente não sabe com precisão o que quer, e a contratada tende a entregar com bugs ou requisitos parciais "apenas para não ter que pagar possíveis multas". O escopo aberto segue o valor "colaboração com o cliente, mais do que negociação de contratos". |
| 2 | 2.4 (início) | XP: exclusivo para software, com práticas de programação (TDD, pares, IC, design incremental). Scrum: gerenciamento de projetos em geral, sem práticas de programação; papéis/artefatos/eventos bem definidos (Scrum Master, sprint, backlogs). |
| 3 | 2.4.1, 2.4.2 (e 2.6) | **Cross-funcional** (multidisciplinar): inclui, além de PO e SM, "todos os especialistas necessários para desenvolver o produto, de forma a não depender de membros externos" (front, back, BD, UI), que tomam as decisões técnicas (linguagem, arquitetura, frameworks). **Auto-organizável**: "autonomia para decidir como e por quem as histórias serão implementadas". *Por quê:* para entregar a cada sprint um incremento potencialmente pronto para produção sem esperar terceiros, e porque não há chefe no time (o SM não é líder; todos têm o mesmo nível hierárquico). No time-box, o time trabalha sem interferência e não presta contas diárias a gerentes. |
| 4 | 2.4.2 (backlog "ordenada por prioridades" e "dinâmico") | **Topo** = histórias de maior prioridade, que o PO vai propor no próximo Planejamento do Sprint; por isso precisam estar claras e com tamanho estimado compatível com a velocidade do time. **Fundo** = menos prioritárias, longe de serem implementadas; podem ser vagas, ser reescritas ou "perder importância" e sair do backlog. O fundo pode ter épicos ainda não detalhados (Cap. 3). |
| 5 | 2.3.3 | Unidade relativa de tamanho/complexidade de histórias, usada "em vez de horas ou homens/hora": as histórias mais simples valem 1, uma duas vezes mais complexa vale 2 etc., muitas vezes em Fibonacci (1, 2, 3, 5, 8, 13); são estimados pelos devs (ex.: Planning Poker). Servem para (i) ordenar as histórias por tamanho, (ii) medir a velocidade (pontos por iteração) e (iii) planejar releases/sprints sem que a soma de uma iteração passe da velocidade. |
| 6 | 2.4.3 | **Revisão do Sprint** = foco no **produto**: o time demonstra ao vivo o que fez ao PO e aos stakeholders convidados; o PO aprova as histórias ou as devolve ao Backlog do Produto (assim como as não concluídas). **Retrospectiva** = foco no **processo**: última atividade do sprint, reunião interna do time para melhorar "o processo, as pessoas, os relacionamentos e as ferramentas"; não serve para "lavar a roupa suja". |
| 7 | 2.4.2; Scrum Guide | Sim. Segundo o Scrum Guide, apenas o PO pode cancelar (ainda que por influência de stakeholders, time ou SM), quando o objetivo do sprint se torna obsoleto (mudança de direção da empresa, de mercado ou de tecnologia). Os itens *done* são revisados e o PO pode aceitá-los; os incompletos são reestimados e voltam ao Backlog do Produto. É raro e custoso (exige um novo Planejamento). É coerente com 2.4.2: o objetivo não muda durante o sprint; se perde o sentido, cancela-se. |
| 8 | 2.3.3 (histórias, tarefas) | Resposta pessoal; modelo: (a) **Avaliar Produto**: *Um cliente que recebeu um pedido deve poder dar uma nota de 1 a 5 estrelas ao produto e escrever um comentário, que aparece na página do produto.* (b) Tarefas de poucos dias: criar a tabela de avaliações no BD; implementar a camada de acesso a dados; implementar o controle (criar/editar/remover avaliação); projetar e implementar o formulário web; mostrar a média e os comentários na página do produto. (c) Há dependências: a camada de dados depende da tabela, o controle depende da camada de dados, e a interface que salva depende do controle; o leiaute/CSS pode ser feito em paralelo. |
| 9 | 2.3.3 (story points são relativos; FAQ "Como definir a velocidade") | Não. Story points são uma escala relativa que cada time define com base nas próprias histórias (1 ponto = a história mais simples *daquele* projeto), e a velocidade é calibrada pela experiência de cada time ao longo das iterações. Os projetos, domínios e clientes são diferentes, então 1 ponto de A não equivale a 1 ponto de B; ter o mesmo tamanho de time e de sprint não cria uma unidade comum. Comparar produtividade exigiria uma medida objetiva compartilhada. |
| 10 | 2.5 (início), 2.5.1 (último parágrafo) e 2.5.3 | Kanban é mais simples e leve: (1) não tem eventos Scrum, nem sprints; o fluxo é contínuo e cada membro puxa as tarefas (*pull*); diárias, revisões e retrospectivas são permitidas, não prescritas; (2) não tem papéis fixos ("pelo menos da forma rígida preconizada por Scrum"), que ficam a cargo do time e da organização; (3) não define a priorização (pode haver PO ou priorização externa); (4) o único artefato é o Quadro Kanban, que inclui o backlog (sem Backlog do Sprint nem Burndown); (5) controla a carga com limites WIP por passo, e não com sprint com time-box, velocidade e objetivo imutável. |
| 11 | 2.4.2, 2.5 | **Quadro Scrum**: cada linha é uma história do sprint e as colunas são estados das tarefas (a fazer, em andamento, em teste, concluída); mostra só o trabalho do sprint atual, ao lado do Backlog do Sprint (é reiniciado a cada sprint); sem limite por coluna. **Quadro Kanban**: a 1ª coluna é o Backlog do Produto e as demais são passos do processo (Especificação, Implementação, Revisão...), cada um com subcolunas em execução/concluídas; os cartões são puxados (*pull*) num fluxo contínuo, sem sprints; cada passo tem limite WIP (soma das duas subcolunas, exceto no último passo; em Especificação contam-se linhas/histórias). É o único artefato do Kanban. |
| 12 | 2.5 (limites WIP) | Só a Implementação viola o WIP: limite 5, mas 3 em implementação + 3 implementadas = 6 > 5. Especificação (limite 2) está OK: 1 história em especificação + 1 linha de tarefas especificadas (os quatro X estão numa só linha, são de uma mesma história) = 2, porque "deve-se somar as histórias da primeira subcoluna [...] com o número de linhas na segunda coluna". Validação (limite 3, último passo) conta só a 1ª subcoluna: 3 = limite. |
| 13 | 2.5 (WIP como trava; times cross-funcionais) | (b). Todos os passos estão no limite: Especificação tem 2 linhas = 2, Implementação 4 + 1 = 5, Validação 3 = 3. O gargalo é a **Validação**: enquanto ela estiver cheia, a tarefa implementada não pode ser puxada, a Implementação continua cheia e não puxa tarefas especificadas, e a Especificação continua travada. Terminar uma validação abre uma vaga que se propaga para trás até liberar uma linha na Especificação. Puxar uma nova história (a) anula a "trava" do WIP e aumenta a sobrecarga ("a qualidade de nossas entregas cai muito"). Como os times Kanban são cross-funcionais, quem está parado pode ajudar na Validação. |
| 14 | 2.5.1 (Brechner, +50%) | O WIP = TP × LT usa valores **médios**: o LT "considera uma tarefa média, pois sabemos que vão existir tarefas mais complexas e mais simples", e o TP é uma estimativa sustentada. Na prática a realidade se afasta da média por "variações no tamanho das tarefas, tarefas bloqueadas devido a fatores externos, etc.", e também por estimativas imprecisas de LT e TP ou flutuações no ritmo do time. Sem a margem, um limite subdimensionado travaria o fluxo e deixaria pessoas ociosas, o outro extremo a evitar. |
| 15 | 2.5.1 (parágrafo final) | **Waterfall**: uma fase detalhada de especificação de requisitos, para dar aos devs "uma ideia clara do sistema que eles deveriam implementar". **Scrum**: sprints com time-box, para "evitar que times aceitem trabalhar em histórias que ultrapassam a sua velocidade de entrega"; e o objetivo do sprint não muda, para "blindar o time de mudanças diárias de prioridade". **Kanban**: limites WIP por passo, uma "trava" contra a sobrecarga e a queda de qualidade, que também serve para recusar trabalho empurrado por gerentes. |
| 16 | 2.5.1 (WIP = TP × LT) | TP = 0,5: A = 2; B = 1,5 → 2; C = 5; D = 2,5 → 3. |
| 17 | 2.6 e 2.7 | (a) O custo de uma mudança sobe pouco entre Requisitos e Projeto e explode em Implementação e Produção: mudar tarde sai muito caro. O capítulo diz que, quando "o custo de mudanças futuras é muito alto, recomenda-se adotar uma fase de design e análise inicial". Por isso, recomenda-se Waterfall ou um método iterativo com fases iniciais fortes (UP com Inception/Elaboração; Espiral com análise de riscos explícita), com especificação detalhada em vez de design incremental e histórias. (b) Sistemas cujas falhas podem matar e que exigem certificação externa, como os das áreas médica e de transporte; também sistemas embarcados/hardware, aeroespaciais e de infraestrutura crítica. |
| 18 | Feitelson, Frachtenberg & Beck (2013), Fig. 2 | **Waterfall** (o artigo agrupa "waterfall or unified process"): uma única vez (*once*); **Evolucionário**: meses; **Ágil**: semanas; **Facebook**: um dia (diária; o artigo descreve um *push* semanal principal e *pushes* diários menores); **Deployment Contínuo**: menos de uma hora (*< hour*). |
| 19 | 2.7 (e 2.6, último bullet) | Não são ágeis porque (i) as iterações duram meses, e não poucas semanas (no Espiral cada volta leva "de 6 a 24 meses"), e (ii) preservam traços do Waterfall: "ênfase em documentação e em uma fase inicial de levantamento de requisitos e depois de design"; o RUP, por exemplo, documenta tudo em UML com ferramentas CASE. A diferença para o Waterfall é que **não são estritamente sequenciais**: têm iterações e pontos de validação. Cada volta do Espiral gera uma versão mais completa (com protótipo), e o RUP repete fases ou o ciclo inteiro, entregando incrementos. |

## Referências

- FEITELSON; FRACHTENBERG; BECK. Development and Deployment at Facebook. 2013.
- SCHWABER; SUTHERLAND. *The Scrum Guide*.
