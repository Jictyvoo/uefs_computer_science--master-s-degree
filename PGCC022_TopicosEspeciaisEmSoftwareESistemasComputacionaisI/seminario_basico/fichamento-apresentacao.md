# Paradigmas de programação: ficha para apresentar

## Se tiver só um minuto

- **Tese:** o nome do paradigma não explica sozinho como o programa funciona nem como ensiná-lo.
- **Capítulo:** trocar classificações rígidas por análise de recursos e comportamentos.
- **Fincher:** explicitar a execução com máquinas nocionais; escolher e sequenciar modelos.
- **Becker:** investigar como os diagnósticos comunicam as regras da linguagem ao aluno.
- **Exemplos para lembrar:** 5/12 = sequencial/reativo; 5/1 = compartilhamento/cópia; caixa/seta = alcance do modelo.
- **Conclusão:** relatar recursos, modelos e atividades ensinados; evitar eleger um paradigma universalmente melhor.

## Os três textos: o que cada um acrescenta

### Krishnamurthi e Fisler (2019): Programming Paradigms and Beyond

- **Natureza:** capítulo de síntese; reúne evidências, debates e perguntas abertas.
- **Argumento:** linguagens combinam recursos; duas linguagens OO podem exigir modelos de execução diferentes.
- **Nos slides:** da sintaxe aos paradigmas (pp. 3-19); estado, aprendizagem, debates e questões abertas completam o argumento.
- **Exemplo para explicar:** em `x = y + 5`, mudar `y` pode atualizar `x` ou não. A sintaxe não resolve: precisamos conhecer a semântica.
- **Ligação central:** máquinas nocionais também permitem comparar linguagens pelo comportamento que explicam (§13.5, p. 383 do capítulo).
- **Frase de fala:** "Dizer que ensinamos Python ou orientação a objetos ainda não diz o que o aluno aprendeu sobre execução."

### Fincher et al. (2020): Notional Machines in Computing Education: The Education of Attention

- **Pergunta:** para onde o aluno precisa olhar para compreender a execução?
- **Método:** revisão de 226 trabalhos; 25 entrevistas docentes; 43 modelos coletados também de outras fontes.
- **Contribuição:** organizar máquinas nocionais por **propósito** (para ensinar o quê), **função** (o que revelar), **foco** (qual aspecto) e **representação** (como mostrar).
- **Nos slides:** "Educar a atenção" até "Diagnosticar: o teste da planilha" (pp. 24-29); "Muito citadas, pouco avaliadas" (p. 31). Também sustenta o contraste Python Tutor/Stepper.
- **Resultado:** conceito recorrente na fundamentação; investigação direta mais limitada. O artigo documenta práticas, sem demonstrar superioridade de um modelo. Na revisão, 3 de 74 artigos com perguntas explícitas tratam de máquinas nocionais nessas perguntas.
- **O que acrescenta ao capítulo:** exemplos, repertórios e sequências para ensinar os comportamentos que os rótulos de paradigmas escondem.
- **Frase de fala:** "Um modelo destaca o que importa agora; quando ele deixa de explicar, precisamos ampliá-lo ou trocá-lo."

### Becker et al. (2019): Compiler Error Messages Considered Unhelpful

- **Pergunta:** por que os diagnósticos são difíceis e quando aprimorá-los ajuda?
- **Método:** corpus manual + busca quase sistemática: 307 trabalhos, não estudantes.
- **Resultado:** intervenções com efeitos positivos, nulos ou inconclusivos; sustentação desigual das recomendações.
- **Nos slides:** "Meio século de queixas" até "O que seria uma boa mensagem?" (pp. 41-47). O capítulo fornece a ponte das sublinguagens; Findler, o exemplo do DrScheme.
- **Cinco dificuldades:** completude = limites da análise; localidade = causa longe do diagnóstico; mapeamento = código transformado; engenharia = custo/manutenção; edição ao vivo = programas incompletos.
- **O que acrescenta:** revisão das evidências sobre diagnósticos. A ligação com paradigmas passa pelos recursos e abstrações comunicados ao estudante.
- **Frase de fala:** "Uma mensagem pode estar correta para o compilador e ainda exigir uma linguagem que o aluno não conhece."

## Exemplos que você precisa conseguir explicar

- **Caixa ou seta? (p. 22):** `b = a` não copia a lista de Python: ambos alcançam a mesma lista. `b.append(3)` faz `a` mostrar `[1, 2, 3]`. Isso é aliasing, mesmo sem ponteiros explícitos.
- **Substituição (p. 23):** `dobro(3+1) → dobro(4) → 4*2 → 8`. A reescrita basta nesse exemplo sem mutação; alterar variáveis exige representar também o armazenamento.
- **Planilha (p. 29):** `A=100; B=A; A=9`. `B=100` na execução sequencial; `B=9` se B mantém uma dependência de A. Diagnostica o modelo que o aluno trouxe.
- **Salário em C (p. 43):** `wage * hours = salary` é inválido; a intenção seria `salary = wage * hours`. lvalue significa, nesse contexto, algo que pode receber atribuição. `*p = salary` pode ser válido com ponteiro adequado; a multiplicação não vira desreferência.
- **Closures (pp. 52-53):** uma função guarda acesso às variáveis do contexto em que nasceu. No exemplo Python, os callbacks compartilham `i` e imprimem 9; a função-fábrica cria um `i` por chamada e recupera 3 para o botão 3. No pseudocódigo anterior, o laço termina com `i=10`; no Python, com `i=9`.
- **Rainfall (pp. 54-55):** parar em `-999`, descartar negativos e calcular a média. Laço único entrelaça tarefas; composição separa etapas. Recursos disponíveis e ensino influenciam o planejamento. O desenho supõe ao menos um valor válido; sem valores, a média precisa de tratamento próprio.

## Apoios dos slides: lembrar pelo argumento

As 48 referências dos slides, incluindo os três textos acima, resumidas a partir do capítulo, das revisões e dos slides. Livros, tese, fórum e documentação aparecem identificados.

| Onde / ideia | Referências e contribuição |
|---|---|
| pp. 10-11: sintaxe | Stefik e Siebert (2013): investigar empiricamente a sintaxe; Stefik e Gellenbeck (2011): palavras-chave podem dificultar a interpretação. |
| p. 15: funcional | Abelson e Sussman (1985), livro SICP: marco do ensino com funções e valores. |
| p. 16: classificação | Krishnamurthi (2008): linguagens cruzam categorias; focar nos recursos. |
| pp. 8-9: aliasing | Fleury (1991), Ma (2007, tese), Tunnell Wilson et al. (2017): dificuldades com parâmetros, referências e modelos mentais. |
| pp. 21, 30: execução | du Boulay et al. (1981): origem da máquina nocional; du Boulay (1986): dificuldades de aprendizagem; Sorva (2013): revisão que defende ensino explícito da execução. |
| p. 30: ensino explícito | Nelson et al. (2017): rastreamento inicial com ganhos relatados; Gupta et al. (2010), Slotta e Chi (2006): mudança conceitual em outros domínios, como apoio teórico. |
| pp. 33, 37: equívocos persistem | Sirkiä e Sorva (2012): erros em simulação; Fisler et al. (2017): escopo, mutação e aliasing em graduandos avançados. |
| p. 36: expectativas humanas | Pea (1986): inteligência oculta atribuída ao programa; Miller (1974; 1975): omissões e dificuldades com controle; Soloway et al. (1983): interpretação dos laços. |
| p. 38: blocos/texto | Weintrop e Wilensky (2015; 2017): comparar compreensão e aprendizagem; vantagem inicial depende do contexto e da etapa. |
| p. 41: diagnósticos importam | Barik et al. (2017): programadores leem mensagens; Seo et al. (2014): erros de build também afetam profissionais. |
| p. 44: níveis | Findler et al. (2002): DrScheme combina progressão de linguagem e diagnósticos adequados. |
| p. 46: resultados diferentes | Denny et al. (2014): sem melhora esperada; Becker (2016): redução de erros no Decaf; Pettit et al. (2017): inconclusivo; Prather et al. (2017): efeitos positivos fracos; Kohn (2019): resultados mistos em Python, conforme a revisão. |
| p. 47: apresentação da mensagem | Marceau et al. (2011): interpretação e destaques; Traver (2010): dificuldades e recomendações; Lee e Ko (2011): personificação no Gidget, em tensão com Pea. |
| pp. 14, 49: objetos | Kay (1993): OO não exige mutação; Eckerdal e Thune (2005): classe ≠ objeto; Bennedsen e Schulte (2007): objects-first pode significar usar objetos, definir classes ou ensinar herança. |
| pp. 49-50: objects-first | de Raadt et al. (2002): adoção de linguagens; Bruce (2005): síntese do debate docente; Hu (2004): argumento de modelagem; Wiedenbeck et al. (1999): procedural favoreceu compreensão global; OO, compreensão dentro da classe; Ehlert e Schulte (2009): ganhos semelhantes no estudo apresentado. |
| pp. 54-55: planejamento | Soloway (1986): combinar planos; Fisler (2014): Rainfall em currículo funcional; Fisler et al. (2016): recursos e bibliotecas também afetam soluções em Java. |
| p. 53: exemplo posterior ao capítulo | Go Authors (2024), documentação: Go 1.22 mudou as variáveis declaradas pelo laço; não generalizar para qualquer atribuição no `for`. |
| p. 58: tipos | Harvey (1993), comentário em fórum: ilustra uma posição no debate; não é evidência experimental. |

## Transições e respostas para a fala

- **Paradigmas → máquinas:** "Se o rótulo explica pouco, qual modelo explica a execução?"
- **Máquinas → erros:** "Esse modelo também aparece quando o ambiente diz que erramos."
- **Erros → debates:** "Essas escolhas reaparecem ao decidir o que ensinar primeiro."
- **Fechamento:** "Precisamos relatar recursos, modelos e atividades, além do nome da linguagem."
- **Máquina nocional ≠ modelo mental:** a primeira é o recurso pedagógico; o segundo é o entendimento construído pelo aluno.
- **Estado ≠ mutação:** estado é a situação dos dados; mutação é sua alteração. Não exige ponteiros.
- **FP elimina aliasing?** Imutabilidade reduz problemas de alteração compartilhada; compartilhamento ainda pode existir.
- **FP venceu no Rainfall?** Os resultados envolvem currículo e recursos; não elegem vencedor universal.
- **Mensagens melhores ensinam mais?** Corrigir rápido, compreender e aprender são resultados diferentes.
- **Reflexões nossas:** hipótese sobre resistência a novas linguagens (p. 11) e LLMs (p. 59); não atribuir aos artigos.

## Fontes de consulta

Os números de página referem-se ao PDF dos slides (68 páginas, contando capa e divisórias). Os títulos permitem localizar o conteúdo se a paginação mudar.

Documentação usada nos exemplos adicionais: [Go 1.22](https://go.dev/doc/go1.22), [recursos OO de Go](https://go.dev/doc/faq#Is_Go_an_object-oriented_language), [nível Intermediate de Racket](https://docs.racket-lang.org/htdp-langs/intermediate.html).

Textos-base:

- Krishnamurthi, S.; Fisler, K. (2019). Programming paradigms and beyond. In: Fincher, S. A.; Robins, A. V. (org.). *The Cambridge Handbook of Computing Education Research*, pp. 377-413. Cambridge University Press. doi:10.1017/9781108654555.014
- Fincher, S. et al. (2020). Notional machines in computing education: The education of attention. *ITiCSE Working Group Reports*, pp. 21-50. doi:10.1145/3437800.3439202
- Becker, B. A. et al. (2019). Compiler error messages considered unhelpful: The landscape of text-based programming error message research. *ITiCSE Working Group Reports*, pp. 177-210. doi:10.1145/3344429.3372508
