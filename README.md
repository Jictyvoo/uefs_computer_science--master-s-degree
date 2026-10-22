# Mestrado

Materiais das disciplinas do mestrado em Ciência da Computação (PGCC/UEFS).

## Ambiente Python

Os projetos Python formam um workspace uv, com um ambiente na raiz e um único
`uv.lock`. Cada disciplina declara as próprias dependências no seu
`pyproject.toml`.

| Disciplina | Membro |
| --- | --- |
| PGCC006 Análise e Projeto de Algoritmos | mestrado-algoritmos |
| PGCC009 Ciência de Dados e Aprendizado de Máquina | mestrado-ciencia-dados |

```bash
uv sync --all-packages --locked
uv run --all-packages python -m ipykernel install --user --name mestrado

uv add --package mestrado-algoritmos numpy
uv lock
```

No IDE, use o Python da `.venv` da raiz e o mesmo kernel nos notebooks.

Para uma nova disciplina, crie um `pyproject.toml` com nome único, use
`tool.uv.package = false` e adicione a pasta em `tool.uv.workspace.members`.

## Containers

Cada ambiente compartilhado tem uma pasta em `containers/` com o seu
`Containerfile`.

| Pasta | Uso |
| --- | --- |
| `containers/python` | Interpretador Python em container para o PyCharm |
| `containers/latex` | TeX Live completo e Inkscape para os projetos LaTeX |

O `.devcontainer/latex` da raiz e o devcontainer do paper de PGCC009 usam a
imagem de `containers/latex`. Pela linha de comando, `latexmk.sh` compila um
projeto nessa imagem e a cria na primeira execução. Cada projeto tem o próprio
`latexmkrc`, e os PDFs saem em `out/`.

```bash
containers/latex/latexmk.sh PGCC009_CienciaDeDados-AprendizadoDeMaquina/projeto-pratico/paper
containers/latex/latexmk.sh <projeto> -C
LATEX_IMAGE_REBUILD=1 containers/latex/latexmk.sh <projeto>
CONTAINER_ENGINE=podman containers/latex/latexmk.sh <projeto>
```

Figuras SVG entram com `\includesvg`, que chama o Inkscape durante a
compilação. Por isso os projetos compilam com `-shell-escape` e só o `.svg` é
versionado.
