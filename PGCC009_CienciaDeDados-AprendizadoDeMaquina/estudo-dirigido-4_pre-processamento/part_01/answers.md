# Estudo Dirigido 4 (Parte 1) - Respostas

Resumo de componentes de código (pandas + scikit-learn) que implementam as quatro categorias de pré-processamento discutidas em sala: limpeza, integração, redução e
transformação.

---

## 1. Limpeza de Dados

A limpeza tem por objetivo remover ruídos, corrigir inconsistências e tratar valores ausentes.

### 1.1 Valores ausentes

```python
import pandas as pd
from sklearn.impute import SimpleImputer, KNNImputer

# Identificação
df.isnull().sum()
df.info()

# Remoção de linhas/colunas com muitos valores ausentes
df.dropna(thresh=int(0.6 * len(df.columns)), inplace=True)  # mantém linhas com ≥60% de valores

# Imputação com constante ou estatística univariada
imp_mean   = SimpleImputer(strategy='mean')      # média (numérico)
imp_median = SimpleImputer(strategy='median')    # mediana (numérico com outliers)
imp_mode   = SimpleImputer(strategy='most_frequent')  # moda (categórico)
imp_const  = SimpleImputer(strategy='constant', fill_value=0)

X_filled = imp_mean.fit_transform(df[['coluna_numerica']])

# Imputação multivariada baseada em vizinhos
imp_knn = KNNImputer(n_neighbors=5)
X_knn = imp_knn.fit_transform(df)
```

### 1.2 Duplicatas e inconsistências

```python
# Remoção de linhas duplicadas
df.drop_duplicates(inplace=True)

# Padronização de strings (ETL + limpeza textual)
df['bairro'] = df['bairro'].str.strip().str.upper()

# Substituição de valores inválidos por NaN
df['coluna'] = df['coluna'].replace(-999, pd.NA)
```

### 1.3 Outliers

```python
from scipy import stats
import numpy as np

# Detecção por z-score (|z| > 3 → suspeito)
z = np.abs(stats.zscore(df[['valor_total']]))
df_clean = df[(z < 3).all(axis=1)]

# Detecção por IQR
Q1, Q3 = df['area_util'].quantile([0.25, 0.75])
IQR = Q3 - Q1
df_clean = df[df['area_util'].between(Q1 - 1.5 * IQR, Q3 + 1.5 * IQR)]
```

---

## 2. Integração de Dados

A integração combina dados provenientes de múltiplas fontes, resolvendo conflitos de esquema, nomenclatura e escala.

```python
import pandas as pd

# Combinação por chave (equivale a SQL JOIN)
df_merged = pd.merge(df_imoveis, df_bairros, on='bairro', how='left')

# Empilhamento vertical (union)
df_all = pd.concat([df_2022, df_2023], ignore_index=True)

# União horizontal (adicionar colunas)
df_wide = pd.concat([df_features, df_labels], axis=1)

# Resolução de conflitos de nomenclatura
df.rename(columns={'domicilio': 'endereco', 'sexo': 'genero'}, inplace=True)

# Verificação de redundância via correlação de Pearson
corr = df.select_dtypes('number').corr()
# Colunas com correlação |r| > 0.95 são candidatas à remoção
```

---

## 3. Redução de Dados

A redução busca diminuir o volume e/ou a dimensionalidade dos dados sem perda significativa de qualidade.

### 3.1 Redução de numerosidade (amostragem)

```python
# Amostragem aleatória simples
df_sample = df.sample(n=1000, random_state=42)

# Amostragem estratificada (mantém proporção de classes)
from sklearn.model_selection import train_test_split
_, df_sample = train_test_split(df, test_size=0.3, stratify=df['classe'], random_state=42)
```

### 3.2 Redução de dimensionalidade

```python
from sklearn.decomposition import PCA
from sklearn.feature_selection import SelectKBest, f_classif, VarianceThreshold

# PCA - projeta em k componentes principais
pca = PCA(n_components=0.95)   # mantém 95% da variância
X_pca = pca.fit_transform(X_scaled)

# Remoção de features com variância quasi-zero
sel_var = VarianceThreshold(threshold=0.01)
X_var = sel_var.fit_transform(X)

# Seleção supervisionada das k melhores features (ANOVA F-test)
sel_k = SelectKBest(score_func=f_classif, k=10)
X_best = sel_k.fit_transform(X, y)
```

---

## 4. Transformação de Dados

A transformação padroniza escalas, converte tipos e altera a granularidade dos dados.

### 4.1 Normalização / Padronização

```python
from sklearn.preprocessing import StandardScaler, MinMaxScaler, Normalizer

# Z-score (zero-mean, unit-variance) - robusto a outliers leves
scaler_z = StandardScaler()
X_z = scaler_z.fit_transform(X)

# Min-Max [0, 1] - preserva a distribuição original
scaler_mm = MinMaxScaler()
X_mm = scaler_mm.fit_transform(X)

# Normalização L2 por amostra (norma de cada linha = 1)
norm = Normalizer(norm='l2')
X_norm = norm.fit_transform(X)
```

### 4.2 Codificação de variáveis categóricas

```python
from sklearn.preprocessing import LabelEncoder, OrdinalEncoder, OneHotEncoder

# Label Encoding (ordinal implícito - cuidado com algoritmos baseados em distância)
le = LabelEncoder()
df['linha_encoded'] = le.fit_transform(df['linha_prox'])

# Ordinal Encoding com ordem explícita
oe = OrdinalEncoder(categories=[['baixo', 'medio', 'alto']])
df[['nivel']] = oe.fit_transform(df[['nivel']])

# One-Hot Encoding (nominal, sem ordem)
ohe = OneHotEncoder(sparse_output=False, handle_unknown='ignore')
X_ohe = ohe.fit_transform(df[['bairro']])

# Alternativa: pandas get_dummies
df = pd.get_dummies(df, columns=['linha_prox'], drop_first=True)
```

### 4.3 Discretização (conversão numérico → categórico)

```python
from sklearn.preprocessing import KBinsDiscretizer
import pandas as pd

# Encaixotamento de igual largura
disc_ew = KBinsDiscretizer(n_bins=5, encode='ordinal', strategy='uniform')
df[['area_faixa']] = disc_ew.fit_transform(df[['area_util']])

# Encaixotamento de igual frequência
disc_ef = KBinsDiscretizer(n_bins=5, encode='ordinal', strategy='quantile')
df[['preco_faixa']] = disc_ef.fit_transform(df[['valor_total']])

# Via pandas (equivalente e mais legível)
df['faixa_area'] = pd.cut(df['area_util'], bins=5, labels=['XS','S','M','L','XL'])
df['quartil']    = pd.qcut(df['valor_total'], q=4, labels=['Q1','Q2','Q3','Q4'])
```

### 4.4 Uso em pipeline (exemplo integrado)

```python
from sklearn.pipeline import Pipeline
from sklearn.compose import ColumnTransformer

num_features = ['area_util', 'valor_total', 'dist']
cat_features = ['linha_prox']

preprocessor = ColumnTransformer(transformers=[
    ('num', StandardScaler(), num_features),
    ('cat', OneHotEncoder(handle_unknown='ignore'), cat_features),
])

pipeline = Pipeline(steps=[
    ('preproc', preprocessor),
    ('clf', DecisionTreeClassifier()),
])

pipeline.fit(X_train, y_train)
```
