# Apresentação do projeto de pesquisa

Slides do projeto de pesquisa sobre LLMs e abstração no ensino de programação. O ponto de entrada é `content/slides.tex`; cada seção tem uma pasta em `content/`, com um arquivo por quadro. O tema Beamer UEFSPlaca e as camadas SVG que ele compõe ficam em `lib/`.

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
