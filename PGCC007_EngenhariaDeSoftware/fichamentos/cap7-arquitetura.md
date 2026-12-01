# Fichamento - Cap. 7: Arquitetura

- **Obra:** VALENTE, Marco Tulio. *Engenharia de Software Moderna: Princípios e Práticas para Desenvolvimento de Software com Produtividade*. 2020. Cap. 7 (versão HTML, engsoftmoderna.info).
- **Epígrafe:** "Architecture is about the important stuff. Whatever that is." - Ralph Johnson.
- **Estrutura:** 7.1 Introdução (7.1.1 Debate Tanenbaum-Torvalds) · 7.2 Arquitetura em Camadas (7.2.1 Três Camadas) · 7.3 Arquitetura MVC (7.3.1 Single Page Applications) · 7.4 Microsserviços (7.4.1 Gerenciamento de Dados · 7.4.2 Quando Não Usar Microsserviços?) · 7.5 Arquiteturas Orientadas a Mensagens (7.5.1 Empresa de Telecomunicações) · 7.6 Arquiteturas Publish/Subscribe (7.6.1 Companhia Aérea) · 7.7 Outros Padrões Arquiteturais · 7.8 Anti-padrões Arquiteturais.

## Ideia central

**Arquitetura de software** é o projeto em **mais alto nível**: o foco sai das classes individuais e vai para unidades maiores (pacotes, componentes, módulos, subsistemas, camadas, serviços) **relevantes** para os objetivos do sistema; numa segunda definição (Ralph Johnson), é o conjunto das **decisões de projeto mais importantes**, aquelas que, uma vez tomadas, **dificilmente podem ser revertidas** (módulos principais, linguagem, banco de dados). **Padrões arquiteturais** propõem uma organização de alto nível, com os principais módulos e as relações permitidas entre eles. O capítulo apresenta **Camadas** (e Três Camadas), **MVC** (clássico e Web, incluindo SPAs), **Microsserviços** (contexto, vantagens, dados e desafios), dois padrões para **escalabilidade e desacoplamento** em sistemas distribuídos, **Filas de Mensagens** e **Publish/Subscribe**, além de **Pipes e Filtros**, **Cliente/Servidor**, **Peer-to-peer** e o anti-padrão **big ball of mud**.

## Resumo por seção

### 7.1 Introdução

- **Primeira definição:** arquitetura = **projeto em mais alto nível**. Os termos pacote, componente, módulo, subsistema, camada e serviço devem ser entendidos, de forma genérica, como **conjuntos de classes relacionadas**; "o nome não importa tanto neste primeiro momento".
- Além do tamanho, o componente precisa ser **relevante** para que o sistema atenda a seus objetivos. Exemplo: o **módulo de persistência** é arquitetural num **sistema de informações**, mas **não** faz parte da arquitetura de um sistema de **IA que diagnostica doenças**, em que a persistência é simples e periférica.
- **Segunda definição (Ralph Johnson, epígrafe):** arquitetura = **decisões de projeto mais importantes**, tão importantes que dificilmente serão revertidas. É **mais ampla** que a primeira: arquitetura não é só um conjunto de módulos, mas um **conjunto de decisões**, entre elas a definição dos módulos principais, a escolha da **linguagem de programação** e do **banco de dados**. Prova: ainda hoje há sistemas críticos com bancos não relacionais e implementados em **COBOL**.
- **Padrões arquiteturais** propõem uma organização de mais alto nível, incluindo os principais módulos e as **relações** entre eles (ex.: um módulo A **pode ou não pode** usar os serviços de um módulo B).
- **Aprofundamento (padrões × estilos):** Taylor et al. distinguem **padrões** (soluções para problemas específicos de arquitetura; ex.: MVC resolve a separação entre apresentação e modelo em interfaces gráficas) de **estilos** (organização dos módulos sem visar um problema específico; ex.: Pipes e Filtros). O livro **não faz essa distinção** e chama todos de padrões arquiteturais.

#### 7.1.1 Debate Tanenbaum-Torvalds

- Início de **1992**, num grupo de discussão da Internet. **Andrew Tanenbaum** (Vrije Universiteit) postou "**Linux está obsoleto**": o Linux seguia uma **arquitetura monolítica**, com todas as funções do SO (processos, memória, sistema de arquivos) num **único executável em modo supervisor**; ele defendia o **microkernel**, em que o kernel faz só as funções básicas e o restante roda como **processos independentes fora do kernel**.
- **Linus Torvalds** (estudante em Helsinki) respondeu que o Linux já era uma realidade, enquanto o microkernel de Tanenbaum tinha diversos problemas e bugs.
- **Ken Thompson** (Unix): é mais fácil implementar um SO com kernel monolítico, mas também mais fácil ele virar uma bagunça à medida que é modificado. Em **2009**, Linus admitiu que o kernel não era mais "simples, pequeno e hiper-eficiente", e sim "grande e inchado".
- **Lição:** arquitetura não são apenas decisões importantes e difíceis de reverter; muitas vezes são decisões cujos **efeitos negativos levam anos** para ficar claros.

### 7.2 Arquitetura em Camadas

- Um dos padrões mais usados desde os primeiros sistemas de grande porte (anos 60 e 70). Classes organizadas em módulos maiores, as **camadas**, dispostas **hierarquicamente, como em um bolo**: uma camada **só pode usar serviços da camada imediatamente inferior**.
- Exemplo clássico: **protocolos de rede**: HTTP (aplicação) usa TCP (transporte), que usa IP (rede), que usa Ethernet (comunicação).
- **Vantagens:** (1) **particiona a complexidade** em componentes menores; (2) **disciplina as dependências** (camada *n* só usa *n-1*), o que ajuda entendimento, manutenção e evolução; fica mais fácil **trocar uma camada** (TCP por UDP) e **reusar uma camada** por várias camadas superiores (o transporte serve a HTTP, SMTP, DHCP).
- **Aprofundamento:** **Dijkstra (1968)**, sistema operacional **THE**: camadas 0 multiprogramação, 1 alocação de memória, 2 comunicação entre processos, 3 gerenciamento de E/S, 4 programas dos usuários.

```mermaid
flowchart TB
    HTTP["Aplicação: HTTP, SMTP, DHCP"] --> TCP["Transporte: TCP ou UDP"]
    TCP --> IP["Rede: IP"]
    IP --> ETH["Comunicação: Ethernet"]
```

#### 7.2.1 Arquitetura em Três Camadas

- Contexto: até o fim dos anos 80, aplicações corporativas (folha de pagamento, estoque, financeiro) rodavam em **mainframes**, monolíticas, acessadas por **terminais burros** (sem processamento, interface textual). Com o avanço de redes e hardware, migraram para outras plataformas, e as três camadas viraram alternativa comum.
- **Interface com o Usuário** (camada de **apresentação**): exibe informação e coleta/processa entradas e eventos (cliques, marcação de texto); pode ser desktop ou Web. Ex.: formulário em que o professor lança notas (colunas nome do aluno e nota).
- **Lógica de Negócio** (camada de **aplicação**): implementa as regras de negócio. Ex.: nota ≥ 0 e ≤ valor da avaliação; após lançar qualquer nota, os alunos são avisados por e-mail.
- **Banco de Dados**: armazena os dados (as notas validadas são salvas).
- Normalmente é **distribuída**: interface na máquina do cliente, lógica num **servidor de aplicação** e o banco de dados à parte. A camada de aplicação pode ter uma **fachada** (facilita o acesso pelos clientes) e um **módulo de persistência** (isola o banco dos demais módulos).
- **Duas camadas:** interface e aplicação unidas numa única camada **no cliente**, mais o banco. **Desvantagem:** todo o processamento ocorre nos clientes, que precisam de **maior poder de computação**.

```mermaid
flowchart LR
    subgraph T3["Três camadas"]
        direction TB
        UI3["Interface com o Usuário<br/>máquina do cliente"] --> APP3["Lógica de Negócio<br/>servidor de aplicação<br/>fachada + persistência"]
        APP3 --> DB3[("Banco de Dados")]
    end
    subgraph T2["Duas camadas"]
        direction TB
        UI2["Interface + Lógica de Negócio<br/>tudo no cliente"] --> DB2[("Banco de Dados")]
    end
```

### 7.3 Arquitetura MVC

- **MVC (Model-View-Controller)**: proposto no fim dos anos 70 e usado em **Smalltalk-80**, uma das primeiras linguagens OO e pioneira em interfaces gráficas (janelas, botões, scroll bars, mouse).
- **Visão:** apresentação da interface gráfica (janelas, botões, menus, barras de rolagem).
- **Controladoras:** tratam e interpretam **eventos de dispositivos de entrada** (mouse, teclado) e podem solicitar alteração no estado do **Modelo** ou da **Visão**. Ex.: na calculadora, o clique em **+** é capturado e vira chamada de método do Modelo; o botão **Dark UI** faz a Controladora pedir à Visão para escurecer as cores.
- **Modelo:** armazena os dados do **domínio** e pode ter métodos que alteram o estado dos objetos de domínio; **não tem conhecimento nem dependência** de Visão e Controladoras.
- Em muitos sistemas não há distinção clara entre Visão e Controladoras (segundo Fowler, nem a maioria das versões de Smalltalk separa). Daí: **MVC = (Visão + Controladores) + Modelo = Interface Gráfica + Modelo**.
- Dependências: a Interface Gráfica **pode depender** do Modelo; o Modelo **não depende** da Interface. A Interface é **observadora** do Modelo: quando o estado do Modelo muda, a interface é atualizada automaticamente.
- **Vantagens:** (1) **especialização do trabalho** (desenvolvedores de **front-end** para a interface; quem faz o Modelo não precisa saber implementar interface); (2) **um Modelo, várias Visões** (hora e minutos exibidos como relógio **analógico** e **digital**); (3) **testabilidade** (objetos não visuais são mais fáceis de testar; separar apresentação do Modelo facilita testar o Modelo).

```mermaid
flowchart LR
    subgraph GUI["Interface Gráfica"]
        V["Visão<br/>janelas, botões, menus"]
        C["Controladoras<br/>eventos de mouse e teclado"]
    end
    U(["Usuário"]) -->|"eventos"| C
    C -->|"altera estado"| M["Modelo<br/>dados e lógica do domínio"]
    C -->|"altera apresentação"| V
    V -->|"consulta"| M
    M -.->|"notifica mudanças, Observador"| V
```

- **Pergunta frequente: MVC × três camadas.** Evolução histórica:
  - **Fim dos anos 70:** MVC nasce para **interfaces gráficas**.
  - **Anos 90:** redes, sistemas distribuídos e bancos de dados se popularizam; surgem aplicações em **três camadas**, e o **MVC é usado dentro da camada de interface**. A aplicação como um todo é três camadas, com MVC na interface.
  - **Anos 2000:** a Web se populariza (HTML, depois HTML + JavaScript) e surgem **frameworks Web que se dizem MVC** (Spring, Ruby on Rails, Django, CakePHP). Eles **adaptaram** o MVC para a Web: **visão** = páginas HTML; **controladores** = processam uma solicitação e geram uma nova visão como resposta; **modelo** = camada que persiste os dados no banco.
  - Conclusão: há **duas vertentes**: a **clássica** (Smalltalk-80) e a **Web** (anos 90 e início dos 2000), que **lembra bastante três camadas**; a confusão de termos vem dessa época.

```mermaid
flowchart LR
    B(["Navegador"]) -->|"requisição HTTP"| CT["Controlador<br/>processa a solicitação"]
    CT --> MD["Modelo<br/>persistência"]
    MD --> BD[("Banco de Dados")]
    CT -->|"gera nova visão"| VW["Visão<br/>página HTML"]
    VW -->|"resposta"| B
```

#### 7.3.1 Exemplo: Single Page Applications

- Na Web tradicional, cada evento (ex.: clicar em **Gravar**) gera ida ao servidor e volta de uma nova página: menos interatividade e responsividade.
- **SPAs** parecem aplicações desktop: ao entrar, carregam para o navegador todo o código (HTML, CSS, JavaScript) e não recarregam a página a cada evento. Exemplo mais conhecido: **GMail**. Ainda há uma parte no servidor, e a comunicação com ela deve ser **assíncrona**.
- Exemplo em **Vue.js**: uma temperatura e um botão **Incrementa** (`incTemperatura`). A interface (visão + controle) fica no HTML dentro da tag `<div>`; o modelo, em JavaScript com Vue.js, dentro da tag `<script>`. Logo, SPAs seguem uma arquitetura **parecida com MVC**.
- O framework propaga automaticamente alterações do modelo para a visão (e vice-versa): **two-way data binding**.

### 7.4 Microsserviços

- **Contexto:** métodos ágeis (Cap. 2) pregam iterações rápidas e releases frequentes, mas a empresa esbarra num **gargalo arquitetural**: em **tempo de execução**, o sistema costuma ser um **monolito**. Mesmo desenvolvido em módulos M1...Mn, roda como **um único processo**, com todos os módulos no **mesmo espaço de endereçamento**.
- **Risco do monolito:** uma mudança de um time T num módulo Mi pode causar **efeito colateral** em Mj (ex.: variável global ou atributo estático compartilhado), risco "maior do que um leitor iniciante pode imaginar". Por isso, empresas com monolitos adotam um **processo de release rigoroso e burocrático**, às vezes com **testes manuais**. Resultado: desenvolvimento ágil, entrada em produção burocrática.
- **Solução:** certos grupos de módulos executam em **processos independentes, sem compartilhamento de memória**; o sistema é decomposto em módulos **também em tempo de execução**, o que reduz muito a chance de mudanças num módulo afetarem outros.
- Separados em processos, um módulo **não consegue** acessar recurso interno de outro (global, atributo estático, interface interna): **por construção**, toda comunicação ocorre via **interfaces públicas**, e quem garante isso é o **sistema operacional**. Microsserviços são um instrumento para garantir que os times **só usem interfaces públicas** (ocultamento de informação, Cap. 5).
- Exemplo do livro: os mesmos 9 módulos em **6 processos**: M1, M2, M3 e M6 isolados; M4+M5 num quinto; M7+M8+M9 num sexto.
- **Nome:** "serviços" porque são processos; **micro** porque não implementam funcionalidades complexas, já que são feitos por **times ágeis pequenos** (cerca de cinco desenvolvedores), sem capacidade para grandes serviços.

```mermaid
flowchart LR
    subgraph MONO["Monolito: um único processo"]
        direction TB
        A1["M1"] --- A2["M2"] --- A3["M3"]
        A4["M4"] --- A5["M5"] --- A6["M6"]
        A7["M7"] --- A8["M8"] --- A9["M9"]
    end
    MONO --> DBM[("Banco único")]

    subgraph MS["Microsserviços: seis processos"]
        direction TB
        P1["M1"] --> D1[("BD 1")]
        P2["M2"] --> D2[("BD 2")]
        P3["M3"] --> D3[("BD 3")]
        P45["M4 + M5"] --> D45[("BD 4")]
        P6["M6"] --> D6[("BD 5")]
        P789["M7 + M8 + M9"] --> D789[("BD 6")]
    end
```

- **Escalabilidade:** num monolito com problema de desempenho, a solução é **escalabilidade horizontal**: replicar o sistema inteiro em outra máquina (instâncias **idênticas**, com os mesmos módulos) e dividir os clientes. Mas o problema pode estar num serviço específico (ex.: **autenticação**); com microsserviços, replica-se **só esse componente**. No exemplo, um segundo servidor passa a rodar **seis instâncias de M1**, e o primeiro roda os demais.

```mermaid
flowchart LR
    subgraph HM["Monolito escalado"]
        direction TB
        S1["Servidor 1<br/>monolito completo"]
        S2["Servidor 2<br/>réplica do monolito completo"]
    end
    subgraph HS["Microsserviços escalados"]
        direction TB
        S3["Servidor 1<br/>M2, M3, M4+M5, M6, M7+M8+M9"]
        S4["Servidor 2<br/>M1 x 6 instâncias"]
    end
```

- **As quatro vantagens do livro:**
  1. **Evolução mais rápida e independente:** cada time tem seu **próprio regime de releases** (deploy independente), sem o processo burocrático do monolito.
  2. **Escalabilidade com granularidade mais fina:** replica-se só o serviço gargalo, e não o sistema inteiro.
  3. **Heterogeneidade tecnológica:** serviços autônomos podem usar linguagens, frameworks e bancos diferentes (cadastro de clientes em **Java + banco relacional**; recomendação em **Python + NoSQL**).
  4. **Falhas parciais:** no monolito as falhas são **totais** (se o banco cai, tudo cai); com microsserviços, se o serviço de **recomendação** cai, os clientes ainda pesquisam e compram, e a área de recomendações mostra um aviso, fica vazia ou some.
- **Viabilizador:** **computação em nuvem**: aluga-se máquina virtual paga por hora, sem comprar e manter hardware e software básico; escalar um serviço horizontalmente vira acrescentar VMs.
- **Aprofundamento: Lei de Conway** (Melvin Conway, **1968**; lei empírica, como a Lei de Brooks do Cap. 1): **empresas tendem a adotar arquiteturas de software que são cópias de suas estruturas organizacionais**; a arquitetura espelha o organograma. Não é coincidência que microsserviços sejam usados principalmente por **grandes empresas de Internet**, com **centenas de times** distribuídos, **descentralizados e autônomos**: cada time, um (ou poucos) serviço(s).

#### 7.4.1 Gerenciamento de Dados

- Na forma pura, microsserviços são **autônomos também em dados**: cada um gerencia os dados de que precisa. Dois serviços **compartilhando o mesmo banco não é recomendável**; o ideal é **um banco por serviço**.
- Motivo: um banco único vira **gargalo à evolução**. Equipes tradicionais têm um **administrador de dados**, que precisa aprovar qualquer mudança (ex.: criar uma coluna) e conciliar interesses conflitantes de várias equipes; suas decisões tendem a ser **lentas e burocráticas**.

```mermaid
flowchart LR
    subgraph RUIM["Não recomendado"]
        direction TB
        X1["M1"] --> XB[("BD compartilhado")]
        X2["M2"] --> XB
    end
    subgraph BOM["Recomendado"]
        direction TB
        Y1["M1"] --> YB1[("BD de M1")]
        Y2["M2"] --> YB2[("BD de M2")]
    end
```

#### 7.4.2 Quando Não Usar Microsserviços?

- Microsserviços são **mais complexos** que um monolito porque, por construção, geram um **sistema distribuído** e herdam todos os seus desafios:
  - **Complexidade:** no mesmo processo, módulos se comunicam por **chamadas de métodos**; em máquinas diferentes, por um **protocolo de comunicação** (ex.: **HTTP/REST**). Os desenvolvedores precisam dominar tecnologias de comunicação em rede.
  - **Latência:** uma chamada de método local tem latência mínima; uma chamada para outra máquina, talvez do outro lado do planeta, tem **custo não desprezível**, pois passa pelo cabo de rede, pelo ar ou pela fibra ótica.
  - **Transações distribuídas:** com um banco por serviço, garantir **atomicidade** em operações que escrevem em mais de um banco fica mais difícil. Ex.: compra de **R$ 2.000,00** dividida em **R$ 1.500,00** no cartão X e **R$ 500,00** no cartão Y, cada cartão num microsserviço: ou os dois são debitados, ou nenhum. Podem ser necessários protocolos como **two-phase commit**.

#### Síntese para a prova: vantagens × desvantagens de microsserviços

Modelo de resposta para "cite duas vantagens e duas desvantagens":

- **Vantagem 1 - deploy e evolução independentes:** cada serviço é um processo separado, comunicando-se só por interfaces públicas; uma mudança num serviço dificilmente quebra outro, e cada time lança releases no próprio ritmo, sem o processo burocrático e os testes manuais do monolito.
- **Vantagem 2 - escalabilidade independente:** replica-se apenas o serviço gargalo (ex.: autenticação, com várias instâncias em outro servidor), em vez de replicar o monolito inteiro.
- **Outras vantagens:** heterogeneidade tecnológica (linguagem e banco por serviço); falhas parciais em vez de totais (cai a recomendação, a loja continua vendendo); times pequenos e autônomos, alinhados à **Lei de Conway**.
- **Desvantagem 1 - complexidade de sistema distribuído:** chamadas de método viram comunicação em rede (HTTP/REST); exige dominar protocolos e lidar com falhas de comunicação.
- **Desvantagem 2 - transações distribuídas e consistência:** com um banco por serviço, operações que escrevem em vários bancos precisam de protocolos como two-phase commit para serem atômicas.
- **Outras desvantagens:** **latência** das chamadas remotas, com custo não desprezível; maior esforço de **gerenciamento** (muitos processos, bancos e implantações; como complemento ao texto do livro, isso inclui monitoramento e infraestrutura de nuvem).
- **Quando não usar:** se a organização não tem o problema que microsserviços resolvem (muitos times com releases frequentes, partes com escala diferente), o custo de um sistema distribuído não compensa; para sistemas e equipes pequenos, um monolito bem modularizado é mais simples. Microsserviços **não são bala de prata**.

| Aspecto | Monolito | Microsserviços |
|---------|----------|----------------|
| Execução | Um único processo, mesmo espaço de endereçamento | Vários processos independentes, sem memória compartilhada |
| Comunicação entre módulos | Chamadas de método, latência mínima | Protocolo de rede (ex.: HTTP/REST), latência não desprezível |
| Isolamento | Um módulo pode afetar outro via global ou atributo estático | Só interfaces públicas, garantido pelo sistema operacional |
| Release / deploy | Único, rigoroso e burocrático, às vezes com testes manuais | Independente por serviço, cada time no seu ritmo |
| Escalabilidade | Horizontal do sistema inteiro (réplicas idênticas) | Granularidade fina: replica só o serviço gargalo |
| Tecnologia | Uma pilha para todo o sistema | Heterogênea: linguagem, framework e banco por serviço |
| Falhas | Totais (o banco cai, tudo cai) | Parciais (cai um serviço, o resto continua) |
| Dados | Banco único, muitas vezes com administrador de dados central | Um banco por serviço (forma pura) |
| Transações | Locais, atomicidade simples | Distribuídas (ex.: two-phase commit) |
| Organização | Times compartilham o mesmo código e processo | Times pequenos e autônomos por serviço (Lei de Conway) |
| Complexidade geral | Menor para começar | Maior: herda todos os desafios de um sistema distribuído |

### 7.5 Arquiteturas Orientadas a Mensagens

- A comunicação entre clientes e servidores é mediada por um terceiro serviço cuja única função é prover uma **fila de mensagens**. **Clientes = produtores** (inserem mensagens); **servidores = consumidores** (retiram e processam). **Mensagem** = registro ou objeto com dados; **fila** = estrutura **FIFO** (first in, first out).
- Pelo lado do cliente, a comunicação fica **assíncrona**: posta a mensagem, ele segue seu processamento. Por isso o serviço de mensagens deve ficar numa **máquina estável e com alto poder de processamento**, e a fila deve ser **persistente** (se o servidor da fila cair, os dados não se perdem). Há soluções prontas no mercado e de código aberto; filas também são chamadas de **brokers de mensagens**.
- **Desacoplamento no espaço:** clientes não precisam conhecer os servidores e vice-versa; o cliente só produz informação, sem saber quem vai consumi-la. Torna a solução **flexível**: os times evoluem com **autonomia**, e atrasos de um time não travam os outros, desde que o **formato das mensagens permaneça estável**.
- **Desacoplamento no tempo:** clientes e servidores não precisam estar **simultaneamente disponíveis**; se o servidor cai, os clientes continuam enfileirando, e ele processa ao voltar. Torna a solução **robusta a falhas**, mas exige um broker estável e capaz de armazenar muitas mensagens, em geral gerenciado pelos **times de infraestrutura**.
- **Escalabilidade:** basta configurar **vários servidores consumindo da mesma fila**.

```mermaid
flowchart LR
    C1["Cliente 1<br/>produtor"] -->|"insere"| Q[["Fila de mensagens FIFO<br/>broker persistente"]]
    C2["Cliente 2<br/>produtor"] -->|"insere"| Q
    Q -->|"retira"| S1["Servidor 1<br/>consumidor"]
    Q -->|"retira"| S2["Servidor 2<br/>consumidor"]
    Q -->|"retira"| S3["Servidor 3<br/>consumidor"]
```

#### 7.5.1 Exemplo: Empresa de Telecomunicações

- Dois sistemas: **vendas** (vende pacotes de voz, dados, TV a cabo) e **engenharia** (ativa os serviços nos equipamentos). O que se vende precisa ser **provisionado** na engenharia.
- Vendas deposita na fila uma mensagem com o pacote vendido; engenharia a lê e ativa o serviço.
- **Trade-off:** pode **não ser em tempo real** (engenharia ocupada com ativações complexas pendentes), mas é bem mais rápido que uma solução **batch** (arquivo diário gerado por vendas e processado à noite pela engenharia, com até quase **24 horas** de espera).

### 7.6 Arquiteturas Publish/Subscribe

- Mensagens passam a se chamar **eventos**; componentes são **publicadores** (*publishers*) e **assinantes** (*subscribers*). Publicadores publicam eventos no serviço de publish/subscribe (em geral numa máquina separada); assinantes **assinam previamente** os eventos de interesse e são **notificados** quando eles são publicados.
- Também oferece **desacoplamento no espaço e no tempo**. **Duas diferenças** em relação a filas:
  1. **Cardinalidade:** em pub/sub, um evento gera notificação em **todos** os assinantes: comunicação **1 para n**, ou **comunicação em grupo**. Na fila, cada mensagem é consumida (retirada) por **um único** servidor: **1 para 1**, ou **ponto-a-ponto**.
  2. **Forma de entrega:** em pub/sub, os assinantes são **notificados assincronamente** (um método deles é executado quando o evento ocorre). Na fila, os consumidores precisam **puxar** (*pull*) as mensagens.
- **Tópicos:** em alguns sistemas, eventos são organizados em **tópicos** (categorias). O publicador informa o tópico do evento, e os assinantes assinam **só os tópicos de interesse**, não todos os eventos do sistema.
- Também chamada de **arquitetura orientada a eventos**; o serviço é um **broker de eventos** (barramento de eventos).
- Lembra o padrão **Observador** (Cap. 6), mas pub/sub é solução para **sistemas distribuídos** (produtores e assinantes são processos distintos, em geral em máquinas diferentes); o Observador não foi proposto nesse contexto.

#### 7.6.1 Exemplo: Companhia Aérea

- O sistema de **vendas** de passagens publica um evento **venda**, assinado por: (1) **milhagens** (creditar milhas); (2) **marketing** (ofertas: aluguel de carro, promoção para executiva); (3) **contabilidade** (registrar a venda).
- Características: (1) **comunicação em grupo** (três assinantes do mesmo evento); (2) **desacoplamento no espaço** (vendas não sabe quem assina); (3) **desacoplamento no tempo** (o broker **reenvia** eventos se um assinante estiver fora do ar); (4) **notificação assíncrona** (assinantes são avisados quando o evento ocorre, sem consultar periodicamente o broker).

```mermaid
flowchart LR
    VE["Sistema de Vendas<br/>publicador"] -->|"publica evento venda"| BR{{"Broker de eventos<br/>tópico venda"}}
    BR -->|"notifica"| MI["Milhagens<br/>assinante"]
    BR -->|"notifica"| MK["Marketing<br/>assinante"]
    BR -->|"notifica"| CO["Contabilidade<br/>assinante"]
```

| Característica | Fila de mensagens | Publish/Subscribe |
|----------------|-------------------|-------------------|
| Desacoplamento no espaço (espacial) | Sim: produtor não conhece o consumidor, e vice-versa | Sim: publicador não sabe quem são os assinantes |
| Desacoplamento no tempo (temporal) | Sim: a fila persistente guarda as mensagens até o consumidor voltar | Sim: o broker reenvia os eventos a assinantes que estavam fora do ar |
| Cardinalidade | 1 para 1, ponto-a-ponto: cada mensagem é retirada por um único consumidor | 1 para n, comunicação em grupo: todos os assinantes recebem o evento |
| Forma de entrega | Consumidor puxa (*pull*) a mensagem | Assinante é notificado assincronamente (*push*, execução de um método) |
| Exemplo do livro | Vendas → engenharia (telecom) | Venda → milhagens, marketing, contabilidade (companhia aérea) |

### 7.7 Outros Padrões Arquiteturais

- **Pipes e Filtros:** arquitetura **orientada a dados**; **filtros** processam a entrada e geram uma nova saída; **pipes** são **buffers** que guardam a saída de um filtro até o próximo lê-la. Filtros não conhecem antecessores nem sucessores (**flexibilidade**, combinações variadas) e, por construção, podem rodar **em paralelo**. Exemplo clássico: comandos Unix, `ls | grep csv | sort` (três filtros, dois pipes; entradas e saídas são arquivos texto).

```mermaid
flowchart LR
    LS["filtro: ls"] -->|"pipe"| GR["filtro: grep csv"] -->|"pipe"| SO["filtro: sort"]
```

- **Cliente/Servidor:** muito usada em serviços básicos de rede; só dois módulos, clientes e servidores, comunicando-se pela rede; o cliente **solicita e aguarda** o processamento. Exemplos: impressão remota, arquivos, bancos de dados e Web.
- **Peer-to-peer:** arquitetura distribuída em que os módulos, chamados **pares**, são **ao mesmo tempo clientes e servidores** (consumidores e provedores de recursos). Ex.: **BitTorrent** (cada aplicação provê arquivos e faz download).

### 7.8 Anti-padrões Arquiteturais

- **Anti-padrão arquitetural:** organização de sistema **não recomendada**. O mais conhecido: **big ball of mud** (grande bola de lama), proposto por **Brian Foote e Joseph Yoder**: qualquer módulo se comunica com praticamente qualquer outro; **não há arquitetura definida**, só uma **explosão de dependências** e um **espaguete de código**; a manutenção fica **muito difícil e arriscada**.
- **Mundo Real:** Sarkar et al. (InfoSys), **IEEE Software, 2009**: modularização de um grande **sistema bancário** nascido no fim dos anos 90, que cresceu **10 vezes**, de **2,5 para mais de 25 milhões de linhas**; um único diretório `sources` tinha quase **15 mil arquivos**. Problemas: (1) o tempo de aprendizado de novos engenheiros subiu de **três para sete meses** em cinco anos; (2) correções de bugs frequentemente introduziam **novos bugs**; (3) o tempo para implementar funcionalidades, mesmo simples, aumentava muito. Documentação detalhada, revisões de código e programação em pares **não atenuaram** o problema, cuja origem era a arquitetura.

## Conceitos e termos em destaque

| Termo | Definição resumida | Seção |
|-------|--------------------|-------|
| Arquitetura como projeto de alto nível | Foco em unidades maiores que classes (pacotes, módulos, camadas, serviços), desde que relevantes para os objetivos do sistema | 7.1 |
| Arquitetura como decisões importantes | Decisões difíceis de reverter: módulos principais, linguagem, banco de dados (Ralph Johnson) | 7.1 |
| Padrão arquitetural; padrão × estilo | Organização de alto nível com módulos e relações permitidas; o livro não distingue padrão de estilo (Taylor et al. distinguem) | 7.1 |
| Arquitetura em camadas | Camada *n* só usa serviços da camada *n-1*; particiona complexidade, disciplina dependências | 7.2 |
| Três camadas | Interface (apresentação), lógica de negócio (aplicação), banco de dados; em geral distribuída | 7.2.1 |
| Duas camadas | Interface + lógica no cliente; desvantagem: todo processamento no cliente | 7.2.1 |
| MVC (Visão, Controladoras, Modelo) | Smalltalk-80; Interface Gráfica (Visão + Controladoras) depende do Modelo, que não depende dela e é observado por ela | 7.3 |
| MVC clássico × MVC Web | Interfaces gráficas desktop × frameworks Web (Spring, Rails, Django, CakePHP) que lembram três camadas | 7.3 |
| Single Page Application; two-way data binding | Todo o código carregado no navegador, comunicação assíncrona com servidor (GMail); framework sincroniza modelo e visão (Vue.js) | 7.3.1 |
| Monolito | Módulos executados como um único processo, no mesmo espaço de endereçamento | 7.4 |
| Microsserviços | Grupos de módulos em processos independentes, sem memória compartilhada, comunicando-se só por interfaces públicas | 7.4 |
| Lei de Conway | Arquiteturas tendem a copiar a estrutura organizacional da empresa (1968) | 7.4 |
| Autonomia de dados; administrador de dados | Um banco por serviço; banco central com aprovação burocrática vira gargalo | 7.4.1 |
| Complexidade, latência, transações distribuídas | Desafios de sistemas distribuídos herdados pelos microsserviços | 7.4.2 |
| Fila de mensagens; broker de mensagens | Intermediário FIFO persistente entre produtores e consumidores | 7.5 |
| Desacoplamento no espaço | Produtor e consumidor não se conhecem | 7.5, 7.6 |
| Desacoplamento no tempo | Produtor e consumidor não precisam estar disponíveis ao mesmo tempo | 7.5, 7.6 |
| Publish/Subscribe; publicador; assinante; evento | Eventos publicados num broker e notificados a todos os assinantes | 7.6 |
| Tópico | Categoria de eventos; assina-se só o que interessa | 7.6 |
| Pipes e Filtros | Filtros processam dados, pipes são buffers; flexível e paralelizável (`ls \| grep csv \| sort`) | 7.7 |
| Cliente/Servidor | Cliente solicita e aguarda; servidor atende (impressão, arquivos, BD, Web) | 7.7 |
| Peer-to-peer; pares | Cada módulo é cliente e servidor (BitTorrent) | 7.7 |
| Anti-padrão; big ball of mud | Organização não recomendada; qualquer módulo fala com qualquer outro (Foote e Yoder) | 7.8 |

## Citações para guardar

- Ralph Johnson: "Architecture is about the important stuff. Whatever that is." (epígrafe)
- Ken Thompson: "Na minha opinião, é mais fácil implementar um sistema operacional com um kernel monolítico. Mas é também mais fácil que ele se transforme em uma bagunça à medida que o kernel é modificado." (7.1.1)
- Linus Torvalds (2009): "Não somos mais o kernel simples, pequeno e hiper-eficiente que imaginei há 15 anos. Em vez disso, nosso kernel está ficando grande e inchado. E sempre que adicionamos novas funcionalidades, o cenário piora." (7.1.1)
- Fowler e Beck: "O coração e a parte mais preciosa de MVC está na separação entre código de interface com o usuário (a Visão, também chamada de apresentação) e a lógica do domínio (o Modelo)." (7.3)
- "Microsserviços são um instrumento para garantir que os times de desenvolvimento somente usem interfaces públicas de outros sistemas. A obediência à essa regra é garantida pelo sistema operacional." (7.4)
- Lei de Conway: "empresas tendem a adotar arquiteturas de software que são cópias de suas estruturas organizacionais." (7.4)

## Exercícios de fixação

| Q | Seção | Resposta resumida |
|---|-------|-------------------|
| 1 | 7.1 | **Falso.** Um componente só faz parte da arquitetura se for **relevante** para os objetivos do sistema, não por ser complexo. Num **sistema de informações**, cujo objetivo é automatizar e persistir informações de processos de negócio, a persistência é arquitetural; num sistema de **IA que diagnostica doenças**, o módulo de persistência é simples e não relevante para o objetivo principal, logo não faz parte da arquitetura. |
| 2 | 7.3 | (1) **Especialização do trabalho**: desenvolvedores de front-end cuidam da interface, e quem implementa o Modelo não precisa saber implementar interface; (2) **várias Visões para o mesmo Modelo**: hora e minutos mostrados como relógio analógico e digital; (3) **testabilidade**: objetos não visuais são mais fáceis de testar, e separar apresentação do Modelo facilita testar o Modelo. |
| 3 | 7.3 (Pergunta frequente) | No **MVC clássico** (Smalltalk-80, interfaces gráficas desktop), a Controladora trata e interpreta **eventos de dispositivos de entrada** (mouse, teclado) e solicita mudanças no estado do Modelo ou da Visão (ex.: botão + da calculadora; Dark UI). Num **framework MVC Web** (Ruby on Rails), a Controladora **processa uma solicitação** (requisição HTTP) e **gera uma nova visão** (página HTML) como resposta, enquanto o modelo é a camada que persiste os dados no banco. A vertente Web adaptou o MVC e lembra bastante três camadas. |
| 4 | 7.4 | (1) **Evolução mais rápida e independente**: cada time tem seu próprio regime de releases, pois mudanças num processo dificilmente afetam outro; (2) **escalabilidade mais fina**: replica-se só o serviço com problema de desempenho (ex.: autenticação), não o monolito inteiro; (3) **tecnologias diferentes** por serviço (Java + relacional no cadastro; Python + NoSQL na recomendação); (4) **falhas parciais**: se a recomendação cai, a loja continua vendendo. |
| 5 | 7.4.2 | Porque microsserviços geram, por construção, um **sistema distribuído** e herdam seus desafios: (1) **complexidade**: chamadas de método viram comunicação via protocolo de rede (ex.: HTTP/REST), exigindo dominar essas tecnologias; (2) **latência**: chamadas remotas têm custo não desprezível, ao contrário das chamadas locais; (3) **transações distribuídas**: com um banco por serviço, operações que escrevem em vários bancos precisam de protocolos como two-phase commit para serem atômicas (compra dividida entre cartões X e Y). Para sistemas e times pequenos, o custo não compensa. |
| 6 | 7.4 (Aprofundamento) | A **Lei de Conway** (1968) diz que empresas tendem a adotar arquiteturas que copiam sua estrutura organizacional. Microsserviços são uma aplicação dela: grandes empresas de Internet, com centenas de times pequenos, autônomos e distribuídos, acabam com um sistema decomposto em serviços independentes, cada time responsável por um (ou poucos) serviço(s), com releases próprios. |
| 7 | 7.5, 7.6 | **Desacoplamento no espaço**: produtores não precisam conhecer consumidores, e vice-versa. **Desacoplamento no tempo**: não precisam estar disponíveis simultaneamente; se o consumidor cai, o produtor continua e o consumidor processa ao voltar. Filas e pub/sub oferecem ambos porque a comunicação é **mediada por um intermediário** (broker): o produtor só fala com o broker, e o broker **armazena** mensagens/eventos (fila persistente; reenvio de eventos a assinantes fora do ar) até o destino estar disponível. |
| 8 | 7.5, 7.6 | Quando precisa integrar sistemas com **comunicação assíncrona**, **autonomia entre times** (espaço) e **robustez a falhas** (tempo), aceitando que a integração possa não ser em tempo real. **Fila**: quando cada mensagem deve ser processada por **um único** consumidor, inclusive para dividir a carga entre vários servidores (vendas → engenharia na telecom; melhor que batch noturno). **Pub/sub**: quando o mesmo evento interessa a **vários** sistemas, que devem ser notificados assim que ele ocorre (venda → milhagens, marketing, contabilidade). |
| 9 | 7.6 | **Tópicos** são categorias de eventos: o publicador informa o tópico de cada evento, e os assinantes assinam **apenas os tópicos de interesse**, em vez de receber todos os eventos do sistema. Filtra o que cada assinante recebe. |
| 10 | 7.1, 7.3, 7.5 | **(F)** Pelas definições do livro, MVC nasceu para interfaces gráficas (Smalltalk-80), e não como adaptação de Camadas; a Controladora trata eventos de entrada, e as **regras de negócio ficam no Modelo**, não no Controle. **(V)** Broker é voltado a ambientes distribuídos; um componente intermediário media a comunicação e desacopla clientes e servidores (como os brokers de mensagens e de eventos das Seções 7.5 e 7.6). **(V)** Um padrão pode resolver o problema e ainda assim não ser adequado: contexto e forças pesam na escolha (ex.: microsserviços resolvem o gargalo de releases, mas trazem a complexidade de sistemas distribuídos; Seção 7.4.2). |

## Referências

- EUGSTER, Patrick et al. The many faces of publish/subscribe. *ACM Computing Surveys*, v. 35, n. 2, p. 114-131, 2003.
- FOWLER, Martin. *Patterns of Enterprise Application Architecture*. Addison-Wesley, 2002.
- FOWLER, Martin. Who Needs an Architect? *IEEE Software*, v. 20, n. 5, p. 11-13, 2003.
- HENNEY, Kevlin; BUSCHMANN, Frank; SCHMIDT, Douglas. *Pattern-Oriented Software Architecture: A Pattern Language for Distributed Computing*, v. 4. John Wiley & Sons, 2007.
- KRASNER, Glenn; POPE, Stephen. A cookbook for using the model-view controller user interface paradigm in Smalltalk-80. *Journal of Object-Oriented Programming*, v. 1, n. 3, p. 26-49, 1988.
- LEWIS, James; FOWLER, Martin. Microservices: a definition of this new architectural term. Blog post, 2014.
- SARKAR, Santonu et al. Modularization of a Large-Scale Business Application: A Case Study. *IEEE Software*, 2009.
