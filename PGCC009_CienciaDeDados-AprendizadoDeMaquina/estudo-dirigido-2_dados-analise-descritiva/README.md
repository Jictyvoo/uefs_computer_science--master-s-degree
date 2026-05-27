# Estudo Dirigido 2 - Análise Descritiva de Dados de Apartamentos

## Atividade

Dado o conjunto de dados de apartamentos à venda, realizar uma análise descritiva e de
visualização dos dados.

O objetivo geral é permitir uma compreensão aprofundada das características e do comportamento do
conjunto de dados, além de fornecer *insights* que possam ser úteis para compradores, vendedores e
gestores municipais.

Podem ser usadas ferramentas de análise como: identificação dos tipos de dados, estatística
descritiva básica (incluindo medidas de centralidade e dispersão), análise de frequência,
visualização de relações entre variáveis, comparações etc.

Incluir análises adicionais que considerem métricas derivadas, como: preço por metro quadrado,
estatísticas por bairro, relação com indicadores socioeconômicos, proximidade da rede de transporte
público etc.

Deve ser entregue o notebook Jupyter construído para realizar a tarefa, com um resumo geral das
descobertas ao final.

---

## Sobre o Dataset

Parte dos dados foi obtida com recursos de análise espacial, coletando informações como: distância
até a estação de metrô mais próxima; Índice de Desenvolvimento Humano (IDH) do bairro onde o imóvel
está localizado; expectativa de vida; renda média etc.

Os dados são georreferenciados com pares de coordenadas latitude/longitude. Algumas entradas podem
conter valores inconsistentes, pois nenhum tratamento de limpeza foi feito após o *web scraping*.

| Coluna             | Descrição                                          |
|--------------------|----------------------------------------------------|
| `id`               | Identificador do anúncio                           |
| `valor_total`      | Preço total pedido (R$)                            |
| `area_util`        | Área útil (m²)                                     |
| `quartos`          | Número de quartos                                  |
| `vagas`            | Número de vagas de garagem                         |
| `valor_condominio` | Taxa mensal de condomínio (R$)                     |
| `suites`           | Número de suítes                                   |
| `banheiros`        | Número de banheiros                                |
| `piscina`          | Piscina (0 = não, 1 = sim)                         |
| `academia`         | Academia (0 = não, 1 = sim)                        |
| `quadra`           | Quadra esportiva (0 = não, 1 = sim)                |
| `link`             | URL do anúncio original                            |
| `bairro`           | Nome do bairro                                     |
| `qtd_dados_bairro` | Quantidade de registros disponíveis para o bairro  |
| `media_idh`        | IDH médio do bairro                                |
| `expectativa_vida` | Expectativa de vida no bairro                      |
| `renda_percapita`  | Renda per capita no bairro (R$)                    |
| `estacao_prox`     | Nome da estação de metrô mais próxima              |
| `linha_prox`       | Linha de metrô mais próxima                        |
| `dist`             | Distância até a estação de metrô mais próxima (m)  |
| `lat`              | Latitude                                           |
| `lon`              | Longitude                                          |

---

## Obtendo os Dados

O arquivo `dados_reduzidos.csv` não está versionado neste repositório. Um gerador sintético está
disponível em `data_gen/` e produz um dataset com a mesma estrutura do original.

### Gerando o dataset

```bash
cd data_gen
go run ./cmd/csv_generator -n 2500 -output ../dados_reduzidos.csv
```

Compilar o binário para uso repetido:

```bash
cd data_gen
go build -o csv_generator ./cmd/csv_generator
./csv_generator -n 2500 -output ../dados_reduzidos.csv
```

### Flags

| Flag      | Padrão                | Descrição                      |
|-----------|-----------------------|--------------------------------|
| `-n`      | `1000`                | Número de registros a gerar    |
| `-output` | `dados_reduzidos.csv` | Caminho do arquivo de saída    |
| `-seed`   | timestamp atual       | Semente para reprodutibilidade |

---

## Entrega

Notebook executado, com todas as saídas (`analise_descritiva.ipynb`), aberto a partir desta pasta
com `dados_reduzidos.csv` presente:

```bash
jupyter notebook analise_descritiva.ipynb
```
