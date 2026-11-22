# Trabalho de pesquisa científica

- `dados`: dados do mapeamento organizados por etapa, cada uma com `fontes/`
  (como recebido):
  - `00-busca`: exportações BibTeX das bases (ACM, IEEE, Scopus e Springer);
  - `01-triagem`: decisões de triagem das sete duplas e a lista consolidada de
    aceitos;
  - `02-categorizacao-swebok`: categorização SWEBOK v4 de todas as duplas e a da
    dupla 05 com as duas leituras.
- `triagem`: ferramentas em Go da triagem (tela de triagem, auditoria, comparação
  com a dupla e envio ao Parsifal) e da categorização SWEBOK v4. Veja
  `triagem/README.md`.
- `coleta_springer` (local, fora do repositório): coletor Python dos metadados
  Springer usado na busca.
