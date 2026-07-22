# Estudo Dirigido 4 - Pré-processamento de Dados (Parte 2)

## Objetivo

Discutir e aplicar, sobre o conjunto de dados do Estudo Dirigido 2 (imóveis de São Paulo),
os métodos de pré-processamento apresentados na Parte 1.

---

## Questões

**A.** Quais métodos de pré-processamento poderiam ser aplicados ao conjunto de dados do
Estudo Dirigido 2, desde a coleta até a preparação para descoberta de conhecimento?
Considere as quatro categorias: coleta/integração, limpeza, redução e transformação.

**B.** Aplique algumas dessas técnicas nos dados reais e discuta os resultados encontrados:
eles confirmam as suposições da questão A?

> A discussão da questão A e a aplicação/resultados da questão B estão em
> `analise_preproc.ipynb` (célula de markdown inicial e células de código executadas,
> respectivamente).

---

## Obtendo os Dados

O notebook lê `dados_reduzidos.csv` a partir desta pasta (`part_02/`); o arquivo não é
versionado. Gere-o com o mesmo gerador usado no Estudo Dirigido 2, apontando a saída para cá:

```bash
cd ../../estudo-dirigido-2_dados-analise-descritiva/data_gen
go run ./cmd/csv_generator -n 2500 -output ../../estudo-dirigido-4_pre-processamento/part_02/dados_reduzidos.csv
```

---

## Entrega

Notebook executado, com todas as saídas (`analise_preproc.ipynb`).
