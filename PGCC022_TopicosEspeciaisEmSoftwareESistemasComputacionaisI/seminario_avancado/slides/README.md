# Slides do seminário avançado

## Apresentação: PBL/PjBL no ensino de computação

O material desta pasta apresenta **PBL e PjBL no ensino de computação**, com foco nos fundamentos, nas experiências relatadas e nos desafios de avaliação. A narrativa segue esta ordem: introdução, conceitos, mapeamento de PBL, relato de PjBL, complemento sobre GenAI, síntese e proposta de desenho, questões para discussão, implicações, referências e encerramento.

A apresentação se apoia em três artigos:

- dos Santos et al. (2021): mapeamento sistemático de PBL no ensino de computação.
- Garcés e Oliveira (2024): relato de quatro ofertas de PjBL em cursos de Engenharia de Software.
- Wang et al. (2026): uso de GenAI em um curso de Engenharia de Software organizado por projeto. Entra como complemento.

Os fichamentos dos três artigos ficam em `../leituras-principais/`, e o roteiro de fala slide a slide fica em `../fichamento-apresentacao.md`. A atividade de rotas em grafos é uma proposta didática própria e aparece identificada como tal nos slides. As figuras em `content/figuras/` mostram os ciclos de PBL e PjBL, a atividade de rotas, a evolução das ofertas e os resultados de Garcés e Oliveira, o uso de GenAI no curso de Wang et al. e os três degraus de evidência (percepção, produto e aprendizagem).

Este diretório contém um tema Beamer inspirado na paleta e na textura fibrosa da arte Publistico. A arte é composta por SVGs vetoriais independentes: `fundo-base.svg`, `rodape-sombra.svg`, `papel-*.svg`, `faixa-titulo.svg` e `caixa-*.svg`. Os templates chamam e empilham as camadas de que precisam: conteúdo usa base, sombra do rodapé, papel e faixa; capa usa a variante alta do papel e faixa; a divisória usa um papel à direita e deixa o lado esquerdo escuro para o mapa de seções; o encerramento usa o papel lobado centralizado. Blocos e citações escolhem fundos SVG em três proporções (larga, coluna e coluna alta), de acordo com o formato da caixa, reduzindo a deformação da textura. A barra colorida faz parte do SVG de cada fundo e é recortada pelo mesmo contorno irregular; as aspas da citação e o marcador da seção atual também usam SVGs próprios.

O fundo base é espelhado: pelagem escura nas quinas superiores, castanha nas inferiores e fios finos nas áreas cinza. A pelagem inferior termina no contorno da sombra do rodapé, para que local, seção e numeração fiquem sobre um fundo liso. O papel tem borda em tufos curtos, sombra por cópias deslocadas e iluminação por gradientes, sem filtros nem imagens embutidas. As transparências usam `fill-opacity` e `stroke-opacity`, o que evita máscaras suaves por elemento no PDF e mantém a renderização rápida.

A divisória lista todas as seções, destacando a atual; os nomes são gravados no arquivo auxiliar, então a lista completa aparece a partir da segunda compilação. Capa, divisórias e encerramento não entram na numeração; divisórias e encerramento mostram local e data no rodapé, e os slides de conteúdo mostram a seção atual e `n / total`. Para nomes longos, `\section[curto]{longo}` usa o título curto no mapa e no rodapé.

A tipografia segue o tema de Engenharia de Software: documento em 12pt (corpo em 12/14,5pt) e títulos de frame em 17pt; tamanhos fixos da faixa, rodapé, mapa e divisórias estão definidos em `publistico-texto.sty`. O tema exige página de 16cm × 9cm (`aspectratio=169`), porque as camadas SVG e as posições dos textos usam essa geometria; outra proporção interrompe a compilação com erro. O rodapé reserva sua altura, então conteúdo que passa da borda do papel gera aviso de `Overfull \vbox`.

Os SVGs do tema não contêm texto. As figuras em `content/figuras/` usam Source Sans 3, a mesma família do corpo dos slides, com setas em `markerUnits="userSpaceOnUse"` para que a ponta não escale com a espessura do traço; o Inkscape precisa encontrar essa fonte, que acompanha o TeX Live. Título, subtítulo, programa, instituição, local, data, seções e numeração são inseridos pelos componentes Beamer usando os metadados, títulos dos frames e contadores do documento. As dimensões dos papéis são fixas por tipo de página para preservar uma área de leitura previsível, com mais altura nas páginas sem rodapé.

## Compilação

Requer LaTeX com Beamer, `latexmk`, Inkscape e os pacotes usados pelo tema. Na pasta deste projeto, execute:

```sh
latexmk -interaction=nonstopmode -halt-on-error
```

Sem LaTeX instalado, use o contêiner do repositório. O script `containers/latex/latexmk.sh` constrói a imagem quando ela ainda não existe e roda o `latexmk` com o usuário atual, para que `out/` não fique com dono `root`:

```sh
../../../containers/latex/latexmk.sh "$PWD" slides.tex
```

`CONTAINER_ENGINE=podman` troca o Docker pelo Podman. O PDF sai em `out/slides.pdf`. A pasta `out/` guarda somente artefatos de compilação e é ignorada pelo Git.

## Estrutura

- `slides.tex`: ponto de entrada; carrega o tema e inclui as seções na ordem da apresentação;
- `content/autores.tex`: dados da apresentação;
- `content/00-capa.tex`, `01-introducao.tex`, `07-questoes.tex`, `08-implicacoes.tex`, `09-referencias.tex` e `10-encerramento.tex`: quadros avulsos;
- `content/02-fundamentos/` a `content/06-sintese/`: uma pasta por seção, com `secao.tex` (divisória) e o arquivo com os quadros da seção;
- `content/figuras/`: figuras SVG dos quadros;
- `lib/beamerthemeUEFSPublistico.sty`: tema público para `\usetheme`;
- `lib/publistico-*.sty`: cores, tipografia, fundos e componentes. As medidas compartilhadas (margem do texto, rodapé, folga da linha de fonte, coluna da divisória e mapa de seções) ficam em macros no início de `publistico-slide.sty` e `publistico-secoes.sty`. `\pubFundo{camadas}` empilha a base, a sombra do rodapé e as camadas listadas, e `\fonte{texto}` posiciona a fonte de uma figura logo acima do rodapé;
- `lib/imagens/`: componentes SVG vetoriais independentes, compostos pelos templates de conteúdo, capa e seção.
