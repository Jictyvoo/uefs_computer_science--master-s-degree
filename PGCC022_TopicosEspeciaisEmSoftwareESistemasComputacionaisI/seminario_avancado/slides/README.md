# Slides do seminário avançado

Este diretório contém um tema Beamer inspirado na paleta e na textura fibrosa da arte Publistico. A arte é composta por SVGs vetoriais independentes: `fundo-base.svg`, `rodape-sombra.svg`, `papel-*.svg`, `faixa-titulo.svg` e `caixa-*.svg`. Os templates chamam e empilham as camadas de que precisam: conteúdo usa base, sombra do rodapé, papel e faixa; capa usa a variante alta do papel e faixa; a divisória usa um papel à direita e deixa o lado esquerdo escuro para o mapa de seções; o encerramento usa o papel lobado centralizado. Os blocos e a citação esticam `caixa-vermelha.svg`, `caixa-ocre.svg` e `caixa-citacao.svg` até o tamanho da caixa, com bordas levemente rasgadas e tons derivados do papel lavanda.

O fundo base é espelhado: pelagem escura nas quinas superiores, castanha nas inferiores e fios finos nas áreas cinza. A pelagem inferior termina no contorno da sombra do rodapé, para que local, seção e numeração fiquem sobre um fundo liso. O papel tem borda em tufos curtos, sombra por cópias deslocadas e iluminação por gradientes, sem filtros nem imagens embutidas. As transparências usam `fill-opacity` e `stroke-opacity`, o que evita máscaras suaves por elemento no PDF e mantém a renderização rápida.

A divisória lista todas as seções, destacando a atual; os nomes são gravados no arquivo auxiliar, então a lista completa aparece a partir da segunda compilação. Capa, divisórias e encerramento não entram na numeração; divisórias e encerramento mostram local e data no rodapé, e os slides de conteúdo mostram a seção atual e `n / total`. Para nomes longos, `\section[curto]{longo}` usa o título curto no mapa e no rodapé.

A tipografia segue a escala do tema de Engenharia de Software: classe em 14pt, títulos de frame em 17pt e tamanhos fixos para faixa, rodapé, mapa e divisórias, definidos em `publistico-texto.sty`. O tema exige página de 16cm × 9cm (`aspectratio=169`), porque as camadas SVG e as posições dos textos usam essa geometria; outra proporção interrompe a compilação com erro. O rodapé reserva sua altura, então conteúdo que passa da borda do papel gera aviso de `Overfull \vbox`.

Os SVGs não contêm texto. Título, subtítulo, programa, instituição, local, data, seções e numeração são inseridos pelos componentes Beamer usando os metadados, títulos dos frames e contadores do documento. As dimensões dos papéis são fixas por tipo de página para preservar uma área de leitura previsível, com mais altura nas páginas sem rodapé.

## Compilação

Requer LaTeX com Beamer, `latexmk`, Inkscape e os pacotes usados pelo tema.
Na pasta deste projeto, execute:

```sh
latexmk -interaction=nonstopmode -halt-on-error
```

O PDF sai em `out/slides.pdf`. A pasta `out/` guarda somente artefatos de
compilação e é ignorada pelo Git.

## Estrutura

- `slides.tex`: ponto de entrada e exemplo mínimo do tema;
- `content/autores.tex`: dados da apresentação;
- `content/`: capa (`\capa`), divisória, exemplos de conteúdo e encerramento
  (`\encerramento{texto}`);
- `lib/beamerthemeUEFSPublistico.sty`: tema público para `\usetheme`;
- `lib/publistico-*.sty`: cores, tipografia, fundos e componentes; as medidas
  compartilhadas (rodapé, coluna da divisória e mapa de seções) ficam em macros
  no início de `publistico-slide.sty` e `publistico-secoes.sty`, e
  `\pubFundo{camadas}` empilha a base, a sombra do rodapé e as camadas listadas;
- `lib/imagens/`: componentes SVG vetoriais independentes, compostos pelos templates de conteúdo, capa e seção.

Edite `content/autores.tex` e os arquivos de `content/` para adaptar a
apresentação ao tema avançado escolhido.
