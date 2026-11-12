# PBL e PjBL no ensino de computação: roteiro de apresentação

## Em um minuto

- **Tese:** problemas e projetos organizam bem a aprendizagem em computação, mas os estudos param em percepção e produto. Falta medir o que cada estudante aprendeu.
- **Estudos centrais:**
  - dos Santos et al. (2021): mapa de 102 estudos sobre PBL em computação.
  - Garcés e Oliveira (2024): quatro ofertas de PjBL em Engenharia de Software.
- **Complemento:** Wang et al. (2026), sobre o uso de GenAI em um curso de Engenharia de Software organizado por projeto.
- **Fichamentos:** [leituras-principais](leituras-principais/README.md).

## Tempo

A apresentação tem de 25 a 30 minutos, seguidos de 10 minutos de discussão e 10 de arguição.

| Bloco | Slides | Tempo |
|---|---|---|
| Abertura | capa, 1-2 | 2 min |
| PBL e PjBL | 3-6 | 5 min |
| Mapeamento (dos Santos) | 7-10 | 5 min |
| PjBL em ES (Garcés e Oliveira) | 11-15 | 6 min |
| Complemento GenAI (Wang) | 16-19 | 4 min |
| Desenho e avaliação | 20-24 | 4 min |
| Fechamento | 25-27, encerramento | 2 min |

## Roteiro slide a slide

### Capa

"Boa tarde. Vou falar de PBL e PjBL no ensino de computação: o que são, o que a literatura mostra e o que ainda falta saber, principalmente sobre avaliação."

### 1. Problemas e projetos: o que muda e como avaliar?

"A pergunta que guia o seminário está no topo: como problemas e projetos organizam a aprendizagem em computação, e que evidências mostram o que cada estudante aprendeu.

- No PBL, o problema vem primeiro e define o que estudar.
- No PjBL, o projeto organiza o curso em etapas até um produto.

As duas siglas se confundem tanto que dos Santos et al. evitaram o termo 'PBL' na busca. Deixo uma pergunta crítica para acompanhar a fala: um produto melhor ou entregue mais rápido prova aprendizagem individual?"

### 2. Dois estudos centrais e um complemento sobre GenAI

"São três artigos.

- **dos Santos et al. (2021):** dá o mapa de PBL em computação, com 102 estudos em vinte anos.
- **Garcés e Oliveira (2024):** mostram PjBL na prática, em quatro ofertas de Engenharia de Software.
- **Wang et al. (2026):** é o complemento. Olham o uso de GenAI em um curso organizado por projeto, com 69 estudantes.

O foco continua em PBL e PjBL. GenAI entra como extensão."

### Seção 01: PBL e PjBL: o que muda?

"Começo separando as duas abordagens."

### 3. PBL parte do problema; PjBL caminha até um produto

"A figura mostra os dois ciclos.

- **PBL:** o problema abre o ciclo, o grupo descobre o que precisa estudar, propõe uma solução e é avaliado. dos Santos resumem isso como a troca de 'conteúdo, problema, solução' por 'problema, conteúdo, solução'.
- **PjBL:** parte de uma ideia e segue por sprints e entregas até um MVP, como em Garcés e Oliveira.

Na prática, os dois se sobrepõem. A diferença é o que organiza o curso: a pergunta ou o produto."

### 4. Planejar PBL envolve cinco elementos, não só o problema

"dos Santos organizam o que encontraram em cinco elementos.

- **Problema:** autêntico e com solução viável no prazo.
- **Ambiente:** reproduzir o mercado tem custo alto.
- **Capital humano:** estudantes, docentes, tutores e parceiros.
- **Conteúdo:** continua essencial, mas o docente passa a selecionar e curar o material.
- **Processos:** objetivos, avaliação e feedback.

A mensagem dos autores é que um curso com PBL precisa ser planejado e ajustado o tempo todo."

### 5. Problema ou projeto? A mesma atividade de rotas em dois formatos

"Para tornar a diferença concreta, trago uma atividade que eu mesmo proponho, sobre menor caminho em grafos.

- **Como PBL:** a pergunta é por que escolher sempre o trecho mais barato não leva à rota mais barata, e o grupo descobre que precisa estudar grafos.
- **Como PjBL:** o desafio é construir um app de rotas para o campus, com sprints e avaliação de produto, processo e de cada integrante.

As duas formas também podem se combinar: o problema vira um marco dentro do projeto."

### 6. O trecho mais barato não garante a rota mais barata

"Este é o exemplo da atividade, com pesos fictícios.

- A rota A começa pelo trecho mais barato, que custa 2, mas termina em 9.
- A rota B começa com 5 e termina em 7.

É o tipo de surpresa que motiva o estudo: o estudante precisa representar o grafo, comparar custos, implementar e testar. Vou voltar a este exemplo quando falar de GenAI."

### Seção 02: Duas décadas de PBL em computação

"Agora, o primeiro estudo central: o mapeamento de dos Santos et al."

### 7. Como o mapeamento chegou a 102 estudos

"É um mapeamento sistemático em quatro bases.

- **Funil:** partiu de 3.837 registros, ficou com 281 após a triagem e com 102 após a leitura completa.
- **Exclusões na triagem:** 29 estudos saíram só porque não tinham download gratuito.
- **Cobertura:** só textos em inglês e com acesso gratuito. Não houve busca manual nem consulta às referências dos estudos incluídos, porque os autores consideraram a amostra grande e de boa qualidade.

Eles próprios dizem que a amostra é ampla, mas não garante completude."

### 8. PBL em computação cresceu após 2009 e concentra-se na graduação

"Os números de contexto:

- Quase 90% dos estudos são de depois de 2009.
- Três quartos estão na graduação.
- A área mais frequente é Engenharia de Software, com 31%.
- O Brasil é o país com mais estudos, e um grupo da UEFS responde por 22% dos brasileiros.

Por que tanta Engenharia de Software? Os autores explicam que PBL se encaixa no próprio processo de desenvolvimento: problema real, trabalho em grupo e entregas contínuas."

### 9. Ganhos relatados e desafios de planejamento

"De um lado, os ganhos que os estudos relatam: motivação, comunicação, trabalho em equipe e habilidades técnicas como programação, requisitos e testes.

Do outro, os desafios que se repetem:

- acertar o tamanho do problema;
- o custo do ambiente;
- a sobrecarga de docentes e estudantes;
- definir objetivos e avaliar se foram alcançados.

Os próprios autores ressalvam que motivação não garante nota nem envolvimento."

### 10. Um mapa amplo do campo, sem estimativa de efeito

"Minha avaliação deste estudo:

- **Forças:** duas décadas, 102 estudos, qualidade avaliada em pares e cada resultado ligado aos estudos que o relatam.
- **Limites:** é uma síntese descritiva, que não compara PBL com outra abordagem. Os autores notam uma visão 'muito otimista' nos estudos primários, e a cobertura é parcial.

Então, o mapa mostra onde e como PBL é usado, não que funcione melhor."

### Seção 03: Quatro ofertas de PjBL em Engenharia de Software

"Saímos do panorama e vamos para uma prática concreta de PjBL."

### 11. Um desenho comum: Scrum, sprints e MVP

"Garcés e Oliveira relatam quatro ofertas, de 2020 a 2023.

- **Turmas:** 126 estudantes, em dois cursos obrigatórios e duas universidades.
- **Desenho:** equipes com papéis de engenharia de software, sprints até um MVP e *sprint reviews*.
- **Avaliação:** a equipe é avaliada pelas entregas. A prova individual existiu em 2020, 2022 e 2023; repare que 2021 ficou de fora."

### 12. Cada oferta corrigiu um problema da anterior

"Cada ano corrigiu algo do anterior:

- **2020:** remoto e com o projeto só na segunda metade do curso.
- **2021:** o projeto começa na primeira semana e as equipes falam com usuários.
- **2022:** três sprints mais longas e a volta da prova individual.
- **2023:** papéis ajustados e a ideia escolhida por votação.

O exemplo mais claro é a prova: em 2021 ela foi retirada, não funcionou, e voltou em 2022."

### 13. Notas de equipe estáveis; dificuldades com tempo e trabalho em equipe

"À esquerda estão as notas médias do projeto de equipe, entre 8,2 e 8,6: estáveis. À direita, as dificuldades declaradas no formulário final:

- 93% tiveram dificuldade em conciliar o projeto com outras atividades;
- 65% citaram comunicação e sincronização da equipe;
- metade não conhecia as tecnologias escolhidas.

Detalhe importante: só 60 dos 126 estudantes responderam."

### 14. Nem toda mudança funcionou, e o relato registra isso

"Este é o ponto que mais valorizo no artigo.

- **Funcionou:** a equipe escolher o projeto e falar com usuários, a prova somada ao projeto e a votação da ideia.
- **Não funcionou:** retirar a prova, a reunião síncrona semanal e os encontros remotos no lugar das aulas gravadas.

A lição dos autores é manter a avaliação individual do conhecimento aplicado ao projeto."

### 15. Relato útil para desenhar cursos, fraco para medir efeito

"Minha avaliação:

- **Forças:** quatro ofertas, cada mudança ligada a um problema observado e o registro honesto do que falhou.
- **Limites:**
  - não há grupo de comparação, e curso, universidade, modalidade e turma mudam ao mesmo tempo;
  - menos da metade respondeu ao formulário final;
  - as notas são de equipe, e quem julga as mudanças são os próprios docentes.

Os autores admitem que ainda faltam critérios para avaliar as habilidades interpessoais de cada estudante."

### Seção 04: Complemento: GenAI em um curso de PjBL

"Agora, o complemento: o que muda quando GenAI entra num curso de projeto."

### 16. Estudantes usaram GenAI do requisito ao teste

"Wang et al. acompanharam 69 estudantes em 18 equipes num projeto de semestre.

- O uso de GenAI era livre, mas cada marco exigia um relatório.
- Omitir o uso contava como má conduta acadêmica.
- Os relatos mostram uso de GenAI do requisito ao teste.

O achado e o limite estão lado a lado na figura. O uso foi amplo, a satisfação foi mista e não houve correlação com a nota. Por outro lado, não há grupo de comparação nem medida individual de aprendizagem."

### 17. Explicar conceitos agradou; gerar código decepcionou

"Os relatos mostram três modos de uso:

- **Explicar conceitos:** a maioria gostou, sobretudo para aprender linguagens e frameworks novos.
- **Refinar:** opiniões mistas. Ajuda a depurar, mas ignora o contexto da disciplina.
- **Gerar código:** decepcionou, com código incorreto, dependências obsoletas e dificuldade de depurar.

E a dependência declarada de GenAI não teve correlação significativa com a nota."

### 18. Sem especificação e decomposição, o código gerado não funcionou

"Em um estudo à parte, dois monitores experientes recriaram um projeto do curso, aumentando aos poucos o detalhe da entrada:

- Só a descrição do app deu um resultado inutilizável.
- Funcionalidades e estrutura deram código que não compilou.
- Só com casos de uso, design detalhado e geração por componente o app funcionou, e ainda com testes incompletos.

A conclusão dos autores é que requisitos, design, decomposição e revisão continuam essenciais."

### 19. Orienta o uso de GenAI, mas não mede aprendizagem

"Minha avaliação:

- **Forças:** relatório obrigatório a cada marco, codificação dupla dos relatos e cenários com esforço registrado.
- **Limites:**
  - são só 18 equipes;
  - a dependência é autodeclarada e a nota é da equipe;
  - os cenários foram feitos por dois monitores experientes, não por estudantes.

Por isso, quando os autores dizem que GenAI 'não prejudica a aprendizagem', essa afirmação se apoia em notas e relatos."

### Seção 05: Como desenhar e avaliar PBL e PjBL

"Para fechar, junto os três estudos e proponho como aplicar."

### 20. Os três estudos param em percepção e produto

"A figura tem três degraus:

1. Percepção: o que os estudantes acharam.
2. Produto: o que foi entregue.
3. Aprendizagem: o que cada um sabe.

Garcés e Oliveira e Wang ficam nos degraus 1 e 2, com formulários, relatos e nota de equipe. Garcés e Oliveira até aplicaram prova individual, mas não relatam os resultados dela. dos Santos mapeiam resultados relatados, sem estimar efeito. A lacuna comum é que nenhum dos três mede a aprendizagem individual depois do curso."

### 21. Cinco decisões para desenhar PBL e PjBL

"Esta é a minha proposta, a partir dos desafios dos dois estudos centrais:

1. definir o que cada estudante deve aprender;
2. escolher um problema autêntico e viável no prazo;
3. ter marcos e feedback desde o início;
4. tornar visíveis os papéis da equipe, sem sobrecarregar os mais experientes;
5. avaliar o produto e também a aprendizagem individual."

### 22. Com GenAI, o estudante especifica, testa e justifica

"Voltando à atividade de rotas: em vez de pedir a solução pronta, o estudante pede à ferramenta que compare as duas rotas e proponha um caso de teste. Depois, ele implementa, testa e justifica o que aceitou ou revisou. É uma proposta minha, alinhada com a recomendação de Wang et al.: especificar, dividir em tarefas pequenas e validar."

### 23. Avaliar separadamente produto, equipe e cada estudante

"A partir da lição de Garcés e Oliveira, separo três avaliações:

- **Produto:** requisitos e testes atendidos.
- **Processo da equipe:** papéis, decisões e contribuições registradas.
- **Cada estudante:** consegue explicar uma decisão técnica e resolver uma tarefa nova sozinho?"

### 24. O que ainda falta saber sobre GenAI em PjBL

"Ficam perguntas em aberto:

- Os próprios autores querem estudar se quem aprende com GenAI desenvolve pensamento crítico de outra forma.
- Também querem saber se orientar a decomposição melhora os artefatos e o tempo dos estudantes.
- Eu acrescento: como medir a contribuição individual quando há código gerado, e o que cada um consegue fazer sem a ferramenta, semanas depois?

O desenho desejável teria grupo de comparação, avaliação individual, mais de uma turma e acompanhamento posterior."

### 25. Como levar PBL e PjBL para nossas disciplinas?

"Abro para discussão com quatro perguntas. Proponho começar pela segunda: que evidência individual mostraria a aprendizagem sem reduzir o projeto a uma prova tradicional?"

### 26. Problema, projeto e GenAI pedem evidência individual

"Fecho com três ideias:

- **PBL:** precisa de um problema autêntico, de tamanho viável e com gestão contínua.
- **PjBL:** marcos, acompanhamento e avaliação individual sustentam a aprendizagem.
- **GenAI:** exige especificar, decompor e validar, e os relatos de uso ainda não medem aprendizagem.

O problema ou o projeto estrutura a experiência, mas a aprendizagem de cada estudante precisa ser verificada."

### 27. Referências

"Estas são as três referências."

### Encerramento

"Obrigado. Fico à disposição para perguntas."

## Perguntas prováveis na arguição

- **Qual a diferença entre PBL e PjBL?**
  - No PBL, o problema define o que estudar e o foco é a investigação.
  - No PjBL, o projeto organiza o curso até um produto.
  - Na prática, os dois se misturam, a ponto de a sigla PBL servir para ambos.
- **Por que o mapeamento não prova que PBL funciona?**
  - É uma síntese descritiva de estudos com desenhos diferentes.
  - Não compara PBL com outra abordagem nem calcula efeito.
  - Os próprios autores apontam o otimismo dos estudos primários.
- **O que significa "29 sem acesso gratuito"?**
  - Na triagem, 29 estudos foram excluídos porque não tinham download gratuito.
  - Junto com o inglês como único idioma e a ausência de busca manual, isso limita a cobertura.
- **Por que não buscaram nas referências dos estudos incluídos?**
  - Essa técnica se chama *snowballing*: ler as referências dos estudos selecionados e procurar quem os cita.
  - Os autores a descartaram por considerarem suficientes o número e a qualidade dos 102 estudos, mas reconhecem que isso tira a garantia de completude.
- **As notas de Garcés e Oliveira mostram que PjBL melhorou?**
  - Não. São notas médias de projeto de equipe, sem grupo de comparação.
  - Curso, universidade e modalidade mudaram ao mesmo tempo.
- **Por que a prova individual voltou?**
  - Em 2021, sem prova, parte da turma deixou a teoria de lado.
  - Os autores avaliaram essa retirada como insatisfatória e reintroduziram a prova em 2022.
- **Wang et al. mostram que GenAI não prejudica a aprendizagem?**
  - Mostram que a dependência declarada não se relacionou com a nota da equipe.
  - Isso não é uma medida individual de aprendizagem, e são só 18 equipes.
- **Por que só três artigos e um sobre GenAI?**
  - Os dois centrais cobrem o panorama de PBL e uma prática direta de PjBL.
  - Wang et al. mostram como uma questão atual entra num curso de projeto, sem tirar o foco do tema.
- **Que estudo faltaria?**
  - Um com grupo de comparação, avaliação individual depois do curso e mais de uma turma.
