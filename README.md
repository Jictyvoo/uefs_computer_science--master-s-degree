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
