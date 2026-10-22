# Slides: Paradigmas de programação

O conteúdo está organizado em seções numeradas. As seções que possuem pasta
própria guardam suas figuras em uma subpasta `img/`. O tema Beamer fica em `lib/`.

## Compilação

Requer uma distribuição LaTeX com os pacotes usados pelo tema, `latexmk` e Inkscape.
Na pasta dos slides, execute:

```sh
latexmk -interaction=nonstopmode -halt-on-error
```

O arquivo `latexmkrc` configura a busca do tema e a conversão de SVGs.
O PDF é gerado em `out/slides.pdf`; essa pasta contém apenas saídas de compilação
e é ignorada pelo Git, exceto pelo seu próprio `.gitignore`.

O fichamento para a apresentação fica em `../fichamento-apresentacao.md`.
