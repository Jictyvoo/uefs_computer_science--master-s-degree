# Apresentação do projeto de pesquisa

Slides do projeto de pesquisa sobre o redesenho de uma disciplina de programação orientada a objetos com LLMs. O ponto de entrada é `content/slides.tex`; cada seção tem uma pasta em `content/`, com um arquivo por quadro. O tema Beamer UEFSPlaca e as camadas SVG que ele compõe ficam em `lib/`. Os quadros só chamam comandos do tema: fontes, cores, medidas e desenhos ficam em `lib/`.

| Arquivo em `lib/` | O que define |
|---|---|
| `placa-cores.sty`, `placa-texto.sty`, `placa-fundos.sty`, `placa-slide.sty`, `placa-capa.sty`, `placa-secoes.sty` | Base do tema |
| `placa-ci.sty` | Grade dos diagramas, tamanhos de letra, `\texto`, `\frase`, `\nota` e `\chip` |
| `placa-componentes.sty` | Módulos, LEDs, visores, barras e ligações |
| `placa-tabelas.sty` | `\tabela`, que ajusta a altura das linhas ao espaço |
| `placa-uml.sty` | Diagramas de classes |
| `placa-java.sty` | Código Java com cores de IDE |
| `imagens/` | Arte em SVG, inclusive as peças `componente-*.svg` |

Todo quadro é um ambiente `diagrama`, cuja unidade é o passo de 3 mm dos furos da placa: coordenadas inteiras caem sobre um furo, e bordas de componentes ficam em meio passo. As cores são `azul` (neutro), `vermelho` (LLM ou limite), `verde` (base ou trabalho sem LLM), `ambar` e `cinza`.

| Comando | Uso |
|---|---|
| `\texto[largura](x,y){...}` | Texto comum |
| `\frase[largura](x,y){...}` | Destaque; com `*`, centralizado em `x` |
| `\nota[largura](x,y){...}` | Observação em cinza; com `*`, centralizada |
| `\modulo[cor](x,y)(l,a){título}{texto}[rodapé]` | Caixa de texto; com `*`, notação em letra de código |
| `\tabela(x,y)(l,a){colunas}{linhas}` | Tabela em um circuito integrado |
| `\ponto{cor}(x,y){rótulo}{texto}` | Item de lista com LED |
| `\visor(x,y){16}[30]{rótulo}` | Número, ou intervalo, em display |
| `\barra(x,y){título}{minutos/cor/rótulo,...}` | Barra de tempo, 5 minutos por segmento; com `*`, legenda abaixo |
| `\java[linhas/cor/rótulo,...](x,y)(l,a){arquivo}` | Código de `content/codigo/arquivo.java`, com faixas opcionais na margem |
| `\classe(x,y)(l){Nome}`, `\usa`, `\compoe`, `\herda` | Diagrama de classes: `\herda{Modo}{EmOrdem,Repetir}` |
| `\fio[cor](x,y)(x,y)`, `\diodo(x,y){l}`, `\tbj(x,y)` | Ligações e transistor; `\fio*` faz a curva em ângulo reto, para dividir ou juntar caminhos |
| `\termo`, `\realce`, `\recuo`, `\espaco`, `\seta` | Marcação dentro de um módulo |

## Compilação

Requer LaTeX com Beamer, `latexmk`, Inkscape e os pacotes usados pelo tema. Nesta pasta, execute:

```sh
latexmk
```

Sem LaTeX instalado, use o container do repositório:

```sh
../../../containers/latex/latexmk.sh "$PWD"
```

O PDF sai em `out/slides.pdf`.

## Fonte dos quadros

A pasta `content/` é a fonte atual dos slides e é editada à mão, com um arquivo por quadro. A compilação parte de `content/slides.tex`, conforme `.latexmkrc`; cada seção tem um `secao.tex` e quadros numerados, e `content/codigo/` guarda os exemplos Java. O `../projeto.toml` está defasado, e o `../gerar.py`, que o usa, não deve ser executado: a geração sobrescreveria os quadros.

Aviso: `projeto.toml` está desatualizado em relação aos quadros atuais. Não execute `gerar.py` nem `build.sh`, pois eles podem sobrescrever o conteúdo.
