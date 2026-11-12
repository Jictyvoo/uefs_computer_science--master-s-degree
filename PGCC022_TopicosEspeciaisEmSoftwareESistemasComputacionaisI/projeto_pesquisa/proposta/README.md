# Proposta do projeto de pesquisa

Proposta do projeto de pesquisa sobre LLMs e abstração no ensino de programação, no formato ACM de duas colunas (`acmart`, `sigconf`). O texto está em `proposta.tex` e as referências em `referencias.bib`.

## Compilação

Requer LaTeX com `latexmk` e a classe `acmart`. Nesta pasta, execute:

```sh
latexmk
```

Sem LaTeX instalado, use o container do repositório:

```sh
../../../containers/latex/latexmk.sh "$PWD"
```

O PDF sai em `out/proposta.pdf`.
