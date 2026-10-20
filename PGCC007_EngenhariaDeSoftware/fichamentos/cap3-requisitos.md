# Fichamento - Cap. 3: Requisitos

- **Obra:** VALENTE, Marco Tulio. *Engenharia de Software Moderna: Princípios e Práticas para Desenvolvimento de Software com Produtividade*. 2020. Cap. 3 (versão HTML, engsoftmoderna.info).
- **Epígrafe:** "The hardest single part of building a software system is deciding precisely what to build." - Frederick Brooks.
- **Estrutura:** 3.1 Introdução · 3.2 Engenharia de Requisitos · 3.3 Histórias de Usuários · 3.4 Casos de Uso · 3.5 Produto Mínimo Viável (MVP) · 3.6 Testes A/B.

## Ideia central

Requisitos definem **o que** o sistema deve fazer (funcionais) e **sob quais restrições** (não-funcionais, ligados à qualidade do serviço). O capítulo apresenta a Engenharia de Requisitos "clássica" (elicitação, documentação, verificação/validação, priorização) e, em seguida, quatro técnicas/documentos: **histórias de usuários** (ágil), **casos de uso** (documentos tradicionais e detalhados; Waterfall/UP), **MVP** (Lean Startup, para quando não se sabe se o problema é relevante e se o produto terá usuários/mercado) e **testes A/B** (seleção de requisitos dirigida por dados).

## Resumo por seção

### 3.1 Introdução

- Requisitos definem o que um sistema deve fazer e sob quais restrições. **Funcionais** = funcionalidades (o que o sistema faz). **Não-funcionais** = restrições ligadas à qualidade do serviço: desempenho, disponibilidade, segurança, portabilidade, privacidade, consumo de memória e disco etc.
- Home-banking: RFs = saldo/extrato, transferências, pagar boleto, cancelar cartão; RNF = disponibilidade de 99,9% (restrição ao funcionamento).
- Erros de requisitos geram retrabalho após o sistema pronto e, no limite, rejeição pelos usuários; não adianta bom design e testes se o sistema não atende às necessidades (Brooks).
- RFs costumam ser escritos em linguagem natural; RNFs, de forma quantitativa, por meio de **métricas**:

| RNF | Métrica |
|-----|---------|
| Desempenho | transações/s; tempo de resposta; latência; vazão (throughput) |
| Espaço | uso de disco, RAM, cache |
| Confiabilidade | % de disponibilidade; tempo médio entre falhas (**MTBF**) |
| Robustez | tempo para recuperar após falha (**MTTR**); probabilidade de perda de dados |
| Usabilidade | tempo de treinamento de usuários |
| Portabilidade | % de linhas de código portáveis |

- Métricas evitam especificações genéricas: em vez de "rápido e com alta disponibilidade", "99,99% de disponibilidade e 99% das transações em qualquer janela de 5 min com resposta ≤ 1 s".
- Classificação de Sommerville: **requisitos de usuário** (alto nível, escritos pelos usuários em linguagem natural, próximos do problema) × **requisitos de sistema** (técnicos, precisos, escritos pelos desenvolvedores, próximos da solução). Um requisito de usuário se expande em vários de sistema (ex.: "permitir TEDs para outro banco" → requisitos que especificam o protocolo interbancário).

### 3.2 Engenharia de Requisitos

- **Engenharia de Requisitos** = conjunto de atividades de descoberta, análise, especificação e manutenção dos requisitos; "engenharia" indica que devem ser sistemáticas, ao longo de todo o ciclo de vida, com técnicas bem definidas.
- Primeira atividade: **Elicitação de requisitos** (elicitar = "fazer sair", Houaiss): interações com stakeholders para descobrir e entender requisitos. Técnicas: entrevistas com stakeholders, questionários, leitura de documentos e formulários, workshops com usuários, protótipos, análise de cenários de uso, **etnografia**.
- Etnografia (do grego *etnos*, povo/cultura; vem da Antropologia): o desenvolvedor se integra ao ambiente dos stakeholders por alguns dias e observa em silêncio, sem interferir nem opinar.
- Depois: **documentar**, **verificar e validar**, **priorizar**.
- Documentação com **histórias de usuário** (ágil, Seção 3.3) ou **Documento de Especificação de Requisitos** (RFs e RNFs em linguagem natural; seções do IEEE 830 na figura do capítulo). **Padrão IEEE 830**: padrão de documento de requisitos proposto nos anos 90, no contexto de processos Waterfall (longa fase inicial de levantamento).
- **Verificação e validação** garantem que os requisitos sejam:
  - **corretos**: contra-exemplo: fórmula de remuneração da poupança especificada errada (prejuízo ao banco ou aos clientes);
  - **precisos** (não ambíguos): contra-exemplo: "60 pontos no semestre ou 60 no Exame Especial e ser frequente" admite duas leituras, (A ou B) e C, ou A ou (B e C); só parênteses desfazem a ambiguidade;
  - **completos**: nenhum requisito importante esquecido;
  - **consistentes**: contra-exemplo: um stakeholder exige 99,9% de disponibilidade e outro acha 90% suficiente;
  - **verificáveis**: deve ser possível testar se foram atendidos; contra-exemplo: "o sistema deve ser amigável".
- **Priorizar**: nem tudo o que o cliente especifica entra nas releases iniciais (restrições de prazo e custo).
- Requisitos mudam "porque o mundo muda" (ex.: regras da poupança alteradas pelo governo), e documento e código devem ser atualizados juntos. **Rastreabilidade** (*traceability*): dado um trecho de código, identificar os requisitos que ele implementa, e vice-versa.
- ER é multidisciplinar e complexa: fatores políticos (stakeholders que temem perder poder e status), falta de tempo dos stakeholders e barreira cognitiva (jargão do domínio que os devs não entendem).
- **Mundo Real** (survey 2016, cerca de duas dezenas de pesquisadores, 228 empresas, 10 países, incluindo o Brasil): principais problemas de requisitos: incompletos/não documentados (48%), falhas de comunicação time-cliente (41%), mudança constante (33%), abstratos (33%), restrições de tempo (32%), comunicação entre membros do time (27%), stakeholders com dificuldade de separar requisitos e soluções (25%), falta de apoio dos clientes (20%), inconsistentes (19%), falta de acesso às necessidades dos clientes ou do negócio (18%).

#### 3.2.1 O que Vamos Estudar?
- Requisitos são a "ponte" entre um problema do mundo real e o software que o soluciona. Três cenários:
  - requisitos que mudam com frequência e sistema não crítico → **Histórias de Usuários** + representante do cliente em tempo integral no time (não vale investir anos num documento detalhado);
  - requisitos estáveis, empresas que só contratam após conhecer todos os requisitos ou certificação de sistemas que lidam com vidas humanas (médico, transporte, militar) → **Casos de Uso**;
  - não se sabe nem se o "problema" é de fato um problema → **MVP** (sistema funcional com o mínimo de funcionalidades para comprovar a viabilidade).

### 3.3 Histórias de Usuários

- Documentos tradicionais (Waterfall) têm centenas de páginas e às vezes levam mais de 1 ano para ficar prontos: (1) ficam obsoletos; (2) a linguagem natural é ambígua e incompleta, exigindo novas conversas; (3) sem essas conversas, o cliente pode rejeitar o sistema no fim.
- Técnica pragmática proposta pelos criadores dos métodos ágeis: especificações textuais completas dão lugar à **conversa com o cliente** (representante no time em tempo integral).
- **3C** (Ron Jeffries): **Cartão** (o cliente escreve, na sua linguagem e em poucas sentenças, uma funcionalidade); **Conversas** (detalhes verbais durante a iteração); **Confirmação** = **testes de aceitação** (teste de alto nível especificado pelo cliente, não é teste automatizado; escrito de preferência no início da iteração; alguns autores sugerem o verso do cartão).
- A história não se reduz a "duas ou três sentenças", como dizem alguns críticos: o cartão é um lembrete e um compromisso. O representante dos clientes fica disponível durante o sprint e aceita a história se ela passar nos testes que ele mesmo definiu; não pode trocar o teste no fim do sprint.
- A ER ocorre ao longo de todo o desenvolvimento; histórias favorecem comunicação verbal, de acordo com o Manifesto Ágil (indivíduos e interações; software funcionando; colaboração com o cliente; resposta a mudanças).
- **INVEST** (iniciais em inglês): **I**ndependentes (implementáveis em qualquer ordem; idealmente sem dependências); **N**egociáveis (convites para conversa; devs implementam detalhes fora do cartão e clientes aceitam argumentos técnicos); têm **V**alor para o cliente (não existe "história técnica", ex.: "implementar em JavaScript, com React no front-end e Node.js no backend"); viável **E**stimar (exige histórias pequenas e devs com experiência no domínio); **S**ucintas/pequenas (as grandes são **épicos**, no fundo do backlog; com sprints de até um mês, as do topo devem ser implementáveis em menos de uma semana); **T**estáveis (critérios de aceitação objetivos; ok: "o cliente pode pagar com cartões de crédito"; contra-exemplo: "um cliente não deve esperar muito para ter sua compra confirmada").
- **Papéis de usuários** (*user roles*): listados antes de escrever histórias, para que elas não fiquem enviesadas para as necessidades de só alguns usuários. Formato: "**Como um [papel de usuário]**, eu gostaria de [realizar algo com o sistema]".
- **Workshop de escrita de histórias**: no início do desenvolvimento, reúne representantes dos principais usuários; pode durar uma semana; resulta em histórias para alguns sprints.

#### 3.3.1 Exemplo: Sistema de Controle de Bibliotecas
- Papéis: **usuário típico** (emprestar, devolver, renovar, pesquisar, reservar, e-mails de novidades), **professor** (empréstimo maior, sugerir compra, doar, devolver em outras bibliotecas) e **funcionário da biblioteca** (cadastrar usuários e livros, dar baixa, estatísticas, e-mails de cobrança, multas). Ex.: "Como usuário típico, eu gostaria de pesquisar por livros".
- A história é uma promessa: os detalhes (campos, filtros, leiaute) são definidos em conversas durante o sprint. O PO pode estender uma história a outros papéis (ex.: doações por qualquer usuário).
- Exemplo de **épico**: "Como professor, eu gostaria de devolver livros em outras bibliotecas", que exige integrar os sistemas das bibliotecas e ter pessoal para transportar os livros.
- Teste de aceitação de "pesquisar por livros": por ISBN, autor, título e data de cadastro, demonstrado na Revisão do Sprint.
- **Aprofundamento (*gold plating*):** os devs, por conta própria, sofisticam a implementação de histórias/requisitos sem pedido do cliente, cobrindo-as com "camadas de ouro" que não geram valor. Evita-se fazendo o representante dos clientes especificar os testes de aceitação.

#### 3.3.2 FAQ
- **RNFs com histórias?** Pode-se e deve-se escrever histórias sobre RNFs (ex.: "tempo de resposta máximo de 1 s"), mas elas **não vão para o backlog** (não faz sentido alocá-las a uma iteração). Servem para refinar os **critérios de conclusão** (*done criteria*) de todas as histórias, ex.: revisão de código focada em desempenho e teste de desempenho antes de cada release.
- **Histórias para estudar nova tecnologia?** Não: histórias são escritas e priorizadas pelos clientes e devem ter valor de negócio. O estudo pode ser uma **tarefa** dentro de uma história; tarefas de aquisição de conhecimento chamam-se ***spikes***.

### 3.4 Casos de Uso

- Documentos textuais de especificação de requisitos, mais detalhados que histórias; escritos na fase de Especificação de Requisitos (Waterfall) pelos desenvolvedores (às vezes chamados de Engenheiros de Requisitos), por exemplo a partir de entrevistas, e validados pelos usuários antes do design.
- **Caso de uso** = passos que um **ator** (em geral um usuário humano, mas pode ser outro sistema de software ou hardware; entidade externa) realiza no sistema com um objetivo. Contém: **nome** (começa com verbo no infinitivo), **ator** principal, **fluxo normal** (passos numerados, "fluxo feliz") e **extensões do fluxo normal** (numeradas pelo passo: 2a, 5a, 5b...).
- Extensões servem para (1) detalhar um passo do fluxo normal (5a/5b) e (2) tratar erros, exceções e cancelamentos (3a). Evite "se" no fluxo normal: decisões viram extensões, que por isso costumam ter mais passos que o fluxo normal.
- Exemplo **Transferir Valores entre Contas** (Ator: Cliente do Banco): fluxo normal 1 *Autenticar Cliente* (incluído); 2 informa agência/conta destino; 3 informa valor; 4 informa data; 5 sistema efetua transferência; 6 sistema pergunta se quer nova transferência. Extensões: 2a conta/agência incorretas → pedir de novo; 3a valor acima do saldo → pedir novo valor; 4a data = hoje ou até 1 ano à frente; 5a data atual → transfere já; 5b data futura → agenda.
- **Inclusão** de outro caso de uso: nome sublinhado (ex.: "Autenticar Cliente"); todos os passos do caso incluído executam antes de prosseguir (semântica de macro).
- Seções opcionais: propósito, pré-condições, pós-condições e casos de uso relacionados.
- Boas práticas: linguagem simples e direta ("como no início do ensino fundamental"; ator + verbo: "o cliente insere o cartão no caixa eletrônico", "o sistema valida o cartão"); **≤ 9 passos** no fluxo normal (Cockburn); se crescer, quebrar em dois ou agrupar passos ("informa login e senha"); não é pseudo-código (sem "se"/"repita até"; ex.: "pesquisa o catálogo até encontrar o produto"); sem tecnologia/design/UI ("pressiona o botão verde"); evitar casos de uso CRUD (usar um único "Gerenciar Professor", em texto livre); padronizar o vocabulário (não usar Cliente num caso e Usuário em outro) com um **glossário** (Thomas & Hunt, *The Pragmatic Programmer*).

#### 3.4.1 Diagramas de Casos de Uso
- **Diagrama de Casos de Uso** (UML) = "índice gráfico" de casos de uso: atores (bonecos) fora do retângulo que marca a fronteira do sistema, casos de uso (elipses) dentro; ligações ator-caso (participa) e caso-caso (inclui/estende). Exemplo: Cliente (Sacar Dinheiro, Transferir Valores, que inclui Autenticar Cliente) e Gerente (Abrir Conta).
- **Aprofundamento**: Larman ("casos de uso são documentos textuais e não diagramas") e Fowler ("a importância de casos de uso está no texto"): o valor está no **texto**. Alguns autores usam o termo **cenários de uso** no lugar de "casos de uso", para evitar confusão com o diagrama.

#### 3.4.2 FAQ
- **Diferença casos de uso × histórias**: resposta simples: casos de uso são mais detalhados e completos. Segundo Cohn, casos de uso documentam um **acordo** entre clientes e time, num formato que ambos leem e aprovam; histórias facilitam o planejamento de iterações e lembram que é preciso conversar sobre os detalhes.
- **Origem**: Ivar Jacobson (um dos pais da UML e do UP), no fim dos anos 80; concebidos como produto principal da fase de Elaboração do UP, que enfatiza comunicação escrita.

### 3.5 Produto Mínimo Viável (MVP)

- Conceito popularizado pelo livro **Lean Startup** (Eric Ries), inspirado na Manufatura Lean (Toyota, desde os anos 50; também origem do Kanban): eliminar desperdício. O maior desperdício em software é passar anos fazendo um sistema que ninguém usa, então, se for para falhar, é melhor falhar rápido.
- **Startups** operam sob grande incerteza; para Ries, quem cria produto ou negócio sob extrema incerteza é empreendedor, em qualquer tipo de organização. Para produtos inéditos, pesquisas de mercado não são confiáveis.
- **MVP** = sistema com requisitos mínimos, suficiente para testar a viabilidade de continuar investindo, isto é, **testar uma hipótese de negócio** com clientes reais. Ciclo **construir → medir → aprender**: construir o MVP, disponibilizá-lo a clientes reais e coletar dados; o passo aprender analisa as métricas e gera o **aprendizado validado**.
- Três decisões possíveis: (1) mais testes (mudar requisitos, interface ou mercado) e repetir o ciclo; (2) sucesso: achou-se um **market fit**, hora de investir; (3) falha após várias tentativas: perecer ou fazer um **pivô** (abandonar a visão original e tentar um novo MVP, com novos requisitos e para um novo mercado, sem esquecer o que se aprendeu).
- **Métricas de vaidade** (superficiais, "fazem bem para o ego"; exemplo clássico: pageviews) × **métricas acionáveis** (ajudam a decidir; e-commerce: % de visitantes que fecham compras, valor de cada ordem, nº de itens comprados, custo de captação de clientes). Ex.: se a maioria compra só 1 item, a ação é incorporar ou melhorar um sistema de recomendação.
- **Métricas de funil** (para MVPs que vendem produtos/serviços): **aquisição** (visitaram), **ativação** (criaram conta), **retenção** (retornaram após criar conta), **receita** (compraram), **recomendação** (recomendaram a terceiros).

#### 3.5.1 Exemplos de MVP
- Um MVP não precisa ser software real (Zappos, Dropbox), mas pode ser (CSIndexbr).
- **Zappos** (1999): o fundador fotografou sapatos em lojas da cidade e os publicou numa página web simples; tudo era manual (cartão, compra nas lojas, envio). Validou a hipótese de que havia mercado para sapatos na internet; anos depois a empresa foi comprada pela Amazon por mais de US$ 1 bi.
- **Dropbox**: vídeo simples de 3 min mostrando o produto; viralizou e a lista de interessados foi de 5 mil para 75 mil. Os arquivos com nomes de quadrinhos atraíam *early adopters*. Hipótese validada: havia interesse por sincronização e backup de arquivos.
- **CSIndexbr** (grupo do autor na UFMG, início de 2018; nome inicial CoreBR): MVP com cerca de 15 conferências de Engenharia de Software, < 200 linhas de Python e gráficos em Google Spreadsheets. Interesse medido por métricas como duração das sessões; depois expandiu para +20 áreas, ~200 conferências, +170 periódicos e de < 100 para > 900 professores.

#### 3.5.2 FAQ
- **Só startups?** Não: MVPs lidam com incerteza, que existe em organizações privadas ou públicas, pequenas, médias ou grandes.
- **Quando não usar:** mercado estável e conhecido; sistemas de missão crítica (ex.: monitoramento de pacientes em UTI).
- **MVP × protótipo:** a diferença está no M, no V e no P. Protótipos não são necessariamente **M**ínimos (podem ter toda a interface, com milhares de funcionalidades), não testam necessariamente a **V**iabilidade com usuários finais (podem ser só para executivos) e não são **P**rodutos.
- **Baixa qualidade?** O MVP deve ter só a qualidade mínima para testar as hipóteses; qualidade a mais é desperdício (o código não precisa ser fácil de manter). Mas não pode ser tão ruim a ponto de prejudicar a experiência do usuário, senão gera **falsos negativos** (ex.: servidor fora do ar invalida a hipótese indevidamente).

#### 3.5.3 Construindo o Primeiro MVP
- Lean Startup não define como construir o primeiro MVP; se nem a ideia estiver clara, recomenda-se um protótipo antes.
- **Design Sprint** (Jake Knapp, John Zeratsky e Braden Kowitz): testa e valida produtos com protótipos, não necessariamente de software; não confundir com o sprint do Scrum. Duração de 5 dias (seg-sex), com equipe multidisciplinar de 7 pessoas (marketing, vendas, logística...), incluindo um **tomador de decisão**. Dia 1: entender e delimitar o problema (convergir); dia 2: propor soluções livremente (divergir); dia 3: escolher a solução vencedora (convergir; a palavra final é do tomador de decisão, não é processo democrático); dia 4: **protótipo** (pode ser só páginas HTML estáticas); dia 5: teste com 5 clientes reais em sessões individuais.
- O Design Sprint não serve só para MVP: também resolve outros problemas (ex.: reformular uma interface já em produção com alta taxa de abandono).

### 3.6 Testes A/B

- **Testes A/B** (*split tests*): duas versões idênticas, exceto por requisitos A e B mutuamente exclusivos; é uma seleção de requisitos dirigida por **dados**, e o vencedor fica no sistema. Usos: comparar MVPs sucessivos ou elementos de interface (leiaute, cor/posição de botão, mensagens, ordem de listas).
- **Versão de controle** (A, original) × **versão de tratamento** (B, novos requisitos). Exemplo do texto: algoritmo de recomendação tradicional × novo. A **taxa de conversão** é a métrica de ganho; no exemplo, % de visitas que viram compras por links recomendados.
- Metade dos usuários vai para cada versão, escolhida **aleatoriamente** na entrada: `if (Math.Random() < 0.5) controle else tratamento`.
- **Tamanho da amostra:** calculadoras (Optimizely). Ex.: conversão 1%, detectar ganho de 10% → **≈ 200 mil** usuários **por grupo** (95% de confiança); conversão 10%, ganho 25% → ≈ 1.800 por grupo. Só sistemas populares conseguem (lojas, buscadores, redes sociais).
- Resultado: se B supera A no ganho esperado após a amostra, teste "ganho por B"; senão, "falhou" (versão A permanece).
- **Aprofundamento (Teste de Hipótese):** H0 (hipótese nula: B não é melhor) × H1 (alternativa); **erro do tipo I** = rejeitar H0 quando verdadeira, ou falso positivo (concluir que B é melhor sem ser); sua probabilidade = **α** (nível de significância, ex. 5%); **nível de confiança** = 1 − α (95%), usado no texto por ser o parâmetro mais comum das calculadoras.
- FAQ: **A/B/n** (mais de um tratamento; basta dividir os acessos em mais grupos aleatórios); **não encerrar antes** de atingir a amostra, mesmo que B pareça ganhar (erro frequente e grave), **nem depois**; **teste A/A** = mesma versão nos dois grupos, deve "falhar" quase sempre e serve para validar a metodologia/infraestrutura (alguns autores recomendam rodar A/A antes de A/B; se um A/A "passar", depurar até achar a causa raiz); **origem dos termos** controle/tratamento: experimentos randomizados controlados da medicina (placebo × droga), um modo cientificamente aceito de provar causalidade.
- **Mundo Real:** Facebook (A/B "dispensa elicitar requisitos de forma antecipada e escrever especificações"); Netflix (cada funcionalidade é um experimento, e se todos falham ela é removida); Microsoft Bing (> 200 experimentos concorrentes por dia em 2013, com aumento de receita de milhões de dólares).

## Conceitos e termos em destaque

| Termo | Definição resumida | Seção |
|-------|--------------------|-------|
| Requisitos Funcionais / Não-Funcionais | O que o sistema faz / com que qualidade; RNF exige **métrica** | 3.1 |
| Requisitos de usuário / de sistema | Alto nível, escritos pelos usuários, próximos do problema / técnicos, escritos pelos devs, próximos da solução (Sommerville) | 3.1 |
| Engenharia de Requisitos; Elicitação de Requisitos | Atividades sistemáticas de descoberta, análise, especificação e manutenção de requisitos; elicitar = "fazer sair" (entrevistas, workshops, etnografia...) | 3.2 |
| Documento de Especificação de Requisitos; Padrão IEEE 830 | Documento em linguagem natural com RFs e RNFs; padrão de documento dos anos 90 (Waterfall) | 3.2 |
| Corretos, precisos, completos, consistentes, verificáveis | Objetivos da verificação e validação de requisitos | 3.2 |
| Rastreabilidade | Código → requisitos que implementa e requisito → código (bidirecional) | 3.2 |
| Histórias de Usuários; Cartão, Conversas, Confirmação; testes de aceitação | 3C de Ron Jeffries | 3.3 |
| INVEST: independentes, negociação, valor, estimar, sucintas, testáveis | Propriedades de boas histórias | 3.3 |
| Épicos | Histórias grandes, no fundo do backlog (ex.: devolver em outras bibliotecas) | 3.3 / 3.3.1 |
| Papéis de usuários; workshop de escrita de histórias | Quem usa o sistema; reunião inicial com representantes dos usuários para escrever histórias | 3.3 |
| Gold plating | Devs sofisticam histórias sem pedido do cliente; evitado com testes de aceitação do cliente | 3.3.1 |
| Spikes | Tarefas (não histórias) de aquisição de conhecimento | 3.3.2 |
| Casos de uso; ator; fluxo normal; extensões do fluxo normal; glossário | Especificação textual dos passos de um ator com um objetivo | 3.4 |
| Diagrama de Casos de Uso; cenários de uso | "Índice gráfico" UML; termo usado por alguns autores no lugar de "casos de uso" | 3.4.1 |
| Lean Startup; startups | Contexto de incerteza extrema (Ries) | 3.5 |
| MVP; construir-medir-aprender; aprendizado validado; pivô | Teste de hipótese de negócio com clientes reais; pivô = abandonar a visão original e tentar novo MVP/mercado | 3.5 |
| Métricas de vaidade / acionáveis / de funil | Superficiais (pageviews) / orientam decisões / aquisição-ativação-retenção-receita-recomendação | 3.5 |
| Design Sprint | 5 dias, 7 pessoas, protótipo testado com 5 clientes (Knapp, Zeratsky, Kowitz) | 3.5.3 |
| Testes A/B; versão de controle; versão de tratamento; taxa de conversão | Experimento aleatorizado entre duas versões | 3.6 |
| Teste de Hipótese | H0/H1, erro tipo I, α, confiança | 3.6 |

## Citações para guardar

- Brooks: "The hardest single part of building a software system is deciding precisely what to build." (epígrafe)
- Cockburn: "eu raramente encontro um caso de uso bem escrito com mais de nove passos no cenário principal de sucesso" (3.4).
- Larman: "casos de uso são documentos textuais e não diagramas" (3.4.1).
- Fowler: "diagramas UML de caso de uso possuem pouco valor - a importância de casos de uso está no texto" (3.4.1).
- Thomas & Hunt: "é muito difícil ser bem sucedido em um projeto no qual os usuários e desenvolvedores referem-se às mesmas coisas usando nomes diferentes" (3.4).
- Ries: "qualquer pessoa que está criando um novo produto ou negócio sob condições de extrema incerteza é um empreendedor, quer saiba ou não" (3.5).

## Exercícios de fixação

| Q | Seção | Resposta resumida |
|---|-------|-------------------|
| 1 | 3.2 (elicitação, V&V) e 3.1 (custo de erros) | V, V, F, V. (1) princípio geral; a ER é "multidisciplinar e complexa"; (2) = elicitação, interação dos devs com stakeholders para descobrir requisitos; (3) **F**: pontos de vista diferentes geram requisitos inconsistentes (ex.: 99,9% × 90% de disponibilidade); (4) V&V garante requisitos corretos, precisos, completos, consistentes e verificáveis, e erros de especificação geram retrabalho. |
| 2 | 3.2 | Entrevistas com stakeholders, questionários, leitura de documentos/formulários, workshops com usuários, protótipos, análise de cenários de uso, etnografia (observação silenciosa no ambiente de trabalho). |
| 3 | 3.3 | Cartão (Card), Conversas (Conversation), Confirmação (Confirmation = testes de aceitação). |
| 4 | 3.3 (papéis, formato) e 3.3.1 (exemplo por papéis) | Pessoal. Formato "Como um [papel], eu gostaria de [realizar algo com o sistema]". Usuário típico: Como usuário típico, eu gostaria de (1) publicar fotos no meu perfil; (2) adicionar amigos; (3) curtir e comentar publicações; (4) enviar mensagens privadas; (5) criar eventos e convidar amigos. Anunciante: Como anunciante, eu gostaria de (1) criar uma campanha segmentada por público; (2) ver um relatório de cliques da campanha. |
| 5 | 3.3 (INVEST) | Negação do INVEST: (1) dependentes (ordem fixa); (2) não negociáveis (cartão já traz toda a especificação); (3) sem valor / "história técnica" (ex. do texto: "implementar em JavaScript, com React e Node.js"); (4) não estimáveis (grandes ou vagas demais); (5) épicos no topo do backlog (deveriam virar histórias de < 1 semana); (6) não testáveis (ex. do texto: "um cliente não deve esperar muito para ter sua compra confirmada"); (7) escritas pelos devs ou enviesadas para um só papel; (8) histórias de estudo de tecnologia (deveriam ser spikes). |
| 6 | 3.3 (definição) e 3.3.1 (exemplo) | Pessoal. Épico = história grande e complexa, no fundo do backlog até ser quebrada. Ex. (sistema acadêmico): "Como aluno, eu gostaria de cursar disciplinas em universidades conveniadas com aproveitamento automático de créditos": exige integrar sistemas de várias instituições e regras de equivalência. É análogo ao épico do texto, "devolver livros em outras bibliotecas" (integração + transporte dos livros). |
| 7 | 3.3.1 Aprofundamento | Os devs, "por conta própria", sofisticam a implementação de histórias/requisitos sem pedido do cliente, cobrindo-as com "camadas de ouro" que não geram valor. Evita-se fazendo o representante dos clientes especificar os testes de aceitação. |
| 8 | 3.4 (formato e boas práticas) | Ex.: Emprestar Livro. Ator: Funcionário da biblioteca. Fluxo normal: 1 *Autenticar Funcionário*; 2 Funcionário informa a identificação do usuário; 3 Funcionário informa o código do exemplar; 4 Sistema registra o empréstimo e calcula a data de devolução; 5 Sistema informa a data de devolução. Extensões: 2a usuário com multa pendente → recusar; 2b limite de empréstimos atingido → recusar; 3a exemplar reservado por outro usuário → informar e cancelar; 4a usuário é professor → prazo maior (detalha um passo). |
| 9 | 3.4 (extensões: detalhar passo / tratar erros) | Ex.: 1a nenhum livro encontrado → sugerir títulos semelhantes; 2a livro sem estoque → oferecer aviso de disponibilidade; 3a usuário não autenticado → *Autenticar Usuário*; 4a endereço não cadastrado → cadastrar novo; 4b endereço fora da área de entrega → pedir outro; 5a entrega expressa → recalcular frete e prazo (detalha um passo); 6a pagamento recusado → pedir outro modo; 7a usuário cancela → manter livros no carrinho. |
| 10 | 3.2.1 (três cenários), com detalhes em 3.3, 3.4 e 3.5 | (1) Histórias: sistema comercial com requisitos que mudam com frequência e não crítico, com representante do cliente disponível (ex.: app de delivery de uma rede de restaurantes). (2) Casos de uso: requisitos estáveis, contratação que exige todos os requisitos antes ou certificação de sistemas que lidam com vidas humanas (médico, transporte, militar), ex.: controle de dosagem de medicamentos num hospital. (3) MVP: não se sabe se o problema é relevante ou se haverá mercado (ex.: startup com serviço inédito). |
| 11 | 3.2.1 (3º cenário) e 3.5 (+ Cap. 2) | A 1ª iteração de XP/Scrum entrega um incremento de um produto cuja necessidade já é aceita (histórias escritas e priorizadas pelo cliente). O MVP serve para quando não se sabe se o "problema" é de fato um problema: testa uma hipótese de negócio com clientes reais e métricas acionáveis (construir-medir-aprender), podendo repetir o ciclo, investir (market fit), pivotar ou perecer. Um MVP nem precisa ser software (Zappos, Dropbox). |
| 12 | 3.5 (pivô); artigo sobre tipos de pivô | Tipos de pivô de Ries usados no artigo: zoom-in (uma funcionalidade vira o produto); zoom-out (o produto vira funcionalidade de um maior); segmento de cliente (mesmo produto, outro público); necessidade do cliente (outro problema do mesmo cliente); plataforma (aplicação ↔ plataforma); tecnologia (mesma solução, outra tecnologia); canal (outro canal de venda/distribuição); captura de valor (outro modelo de monetização); motor de crescimento (viral, pago ou recorrente); arquitetura de negócio (alta margem/baixo volume ↔ baixa margem/alto volume). Tipologia apresentada na [Seção 2.3 do artigo](https://arxiv.org/pdf/1710.04037), com os dez tipos de Ries. |
| 13 | 3.5.1 (Zappos, modelo análogo) | Easy Taxi (Rio, 2011, Tallis Gomes, Startup Weekend): MVP "Mágico de Oz", uma página web com formulário (nome, telefone, endereço) que gerava um e-mail para os sócios; eles buscavam no Google Maps um ponto de táxi próximo, ligavam manualmente e devolviam ao passageiro o tempo de espera. Validou que muita gente usaria um serviço para chamar táxi. A hipótese de adesão das cooperativas falhou, e houve pivô para atender diretamente taxistas sem cooperativa. É análogo à Zappos: software mínimo com processo manual por trás. |
| 14 | 3.5 (MVP; métricas de vaidade, acionáveis e de funil) | Pessoal. (1) Catálogo pequeno, busca por artista/música, streaming e playlists simples; sem recomendação nem recursos sociais. (2) Aplicação web em navegador de PC (Windows/Mac), pois em 2008 o acesso móvel era limitado. (3) Interface: ver o rascunho em Q14, abaixo, com busca, resultados, playlists e player. (4) Evitar métricas de vaidade (pageviews, total de cadastros) e usar acionáveis e de funil: aquisição, ativação (contas criadas), retenção (volta em 7/30 dias), tempo de escuta por sessão, receita (conversão para assinatura paga), recomendação (convites). |
| 15 | 3.6 (cálculo detalhado em Q15, abaixo) | (1) Uma métrica possível é a proporção de visitantes expostos à mensagem que concluem a compra, medida da mesma forma nos dois grupos. (2) Interpretando o ganho como relativo, 5% × 1,01 = 5,05%. Na calculadora de Evan Miller, com conversão inicial de 5%, efeito mínimo relativo de 1%, significância de 5% e poder de 80%, o resultado é 2.986.813 participantes por grupo (5.973.626 no total). O poder de 80% foi adotado porque o enunciado não o fixa. Um aumento de 5% para 6% seria de 1 ponto percentual, equivalente a 20% relativos, e corresponderia a outro cálculo. |

### Q14 - Rascunho da interface do MVP

Uma possibilidade para o MVP web de streaming proposto na resposta:

```text
+------------------------------------------------------------------+
| MUSICA - MVP                 Buscar: [artista ou musica] [Buscar]|
+------------------+-----------------------------------------------+
| MINHAS PLAYLISTS | RESULTADOS                                    |
| [+ Nova playlist]| Musica / artista          Ouvir    Adicionar  |
| Favoritas        | Faixa A - Artista X      [Tocar]  [+ Playlist]|
| Para estudar     | Faixa B - Artista Y      [Tocar]  [+ Playlist]|
|                  |                                               |
+------------------+-----------------------------------------------+
| Tocando: Faixa A - Artista X  [Pausar] 01:23 / 03:45  Volume [==]|
+------------------------------------------------------------------+
```

### Q15 - Tamanho da amostra do teste A/B

Calculadora: [Sample Size Calculator, de Evan Miller](https://www.evanmiller.org/ab-testing/sample-size.html#!5;80;5;1;1), que explicita o poder estatístico e tem código de cálculo público (o enunciado cita a Optimizely como exemplo de calculadora).

| Parâmetro | Valor |
|-----------|-------|
| Conversão inicial (*Baseline conversion rate*) | 5% |
| Efeito mínimo detectável (*Minimum Detectable Effect*) | 1%, opção **Relative** |
| Conversão correspondente ao ganho | 5,05% |
| Diferença absoluta entre proporções | 0,0005 = 0,05 ponto percentual |
| Poder estatístico (1 − β) | 80% |
| Significância (α) | 5%, teste bilateral |
| Tamanho por variante | **2.986.813 participantes** |
| Total para A e B | **5.973.626 participantes** |

No [código da calculadora](https://www.evanmiller.org/ab-testing/sample-size-fixed.js), `num_subjects(0.05, 0.80, 0.05, 0.0005) = 2986812.607759278`, arredondado para 2.986.813. A mesma fórmula em Python, só com a biblioteca padrão (a diferença nas casas decimais vem da aproximação do quantil normal usada no site; o inteiro final é o mesmo):

```python
from math import ceil, sqrt
from statistics import NormalDist

p = 0.05
delta = p * 0.01
alpha = 0.05
power = 0.80
normal = NormalDist()
z_alpha = normal.inv_cdf(1 - alpha / 2)
z_power = normal.inv_cdf(power)
sd1 = sqrt(2 * p * (1 - p))
sd2 = sqrt(p * (1 - p) + (p + delta) * (1 - p - delta))
n = ceil(((z_alpha * sd1 + z_power * sd2) / delta) ** 2)
print(n, 2 * n)
```

A amostra vale para a métrica escolhida na resposta e pressupõe conversão inicial de 5%.

## Referências

- RIES, Eric. *The Lean Startup*.
- MILLER, Evan. *Sample Size Calculator*. Disponível em: https://www.evanmiller.org/ab-testing/sample-size.html.
- Artigo sobre tipos de pivô em startups (Seção 2.3). Disponível em: https://arxiv.org/pdf/1710.04037.
