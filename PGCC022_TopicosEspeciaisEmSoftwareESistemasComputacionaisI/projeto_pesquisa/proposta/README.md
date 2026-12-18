# Proposta do projeto de pesquisa

Proposta do projeto de pesquisa sobre o redesenho de uma disciplina de programação orientada a objetos com LLMs, no formato ACM de duas colunas (`acmart`, `sigconf`). O texto está em `proposta.tex` e as referências em `referencias.bib`.

## Modelo ACM

Os arquivos abaixo vêm, sem alteração, do pacote `acmart-primary.zip`, o modelo oficial da [ACM](https://www.acm.org/publications/proceedings-template), versão 2.22 de 24/11/2026:

- `acmart.cls`: classe do documento;
- `ACM-Reference-Format.bst`: estilo das referências.

Por estarem nesta pasta, eles têm prioridade sobre a versão instalada no sistema. Os demais arquivos do pacote (exemplos, documentação, estilos para `biblatex` e o logotipo de um periódico) não são usados. Para atualizar o modelo, substitua os dois arquivos.

## Compilação

Requer LaTeX com `latexmk` e os pacotes que a classe carrega, como `booktabs`, `hyperref`, `libertine` e `natbib`. Nesta pasta, execute:

```sh
latexmk
```

Sem LaTeX instalado, use o container do repositório:

```sh
../../../containers/latex/latexmk.sh "$PWD"
```

O PDF sai em `out/proposta.pdf`.

## Organização do texto

`proposta.tex` contém a classe, o preâmbulo, as entradas das seções e a bibliografia. As definições ACM e macros locais ficam em `preambulo.tex`; o conteúdo está em `secoes/`, com subdivisões próprias para Fundamentos e Metodologia. As tabelas ficam em `tabelas/` e são incluídas no ponto correspondente do texto. O código de exemplo está em `secoes/04-fundamentos/05-codigo-avancar.tex`. Compile a partir desta pasta com `latexmk` ou com o comando de container indicado acima.
