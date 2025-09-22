# Design e Arquitetura do Rate Limiter

## Visão Geral

O Rate Limiter é um sistema projetado para controlar a frequência de requisições a uma API ou serviço, ajudando a prevenir abusos, ataques de negação de serviço (DoS) e garantindo uma distribuição justa dos recursos do sistema entre os usuários.

Este sistema implementa um algoritmo de janela deslizante (sliding window) para controlar as taxas de requisição, permitindo limitar requisições tanto por endereço IP quanto por token de API. Quando um limite é excedido, o sistema bloqueia temporariamente as requisições adicionais daquele IP ou token específico.

### Principais Características

- **Limitação por IP**: Controla a taxa de requisições por endereço IP
- **Limitação por Token**: Controla a taxa de requisições por token de API
- **Algoritmo de Janela Deslizante**: Contabiliza requisições de forma precisa dentro de um intervalo de tempo
- **Bloqueio Temporário**: Bloqueia temporariamente IPs ou tokens que excedam os limites
- **Configuração Flexível**: Permite ajustar limites e tempos de bloqueio via variáveis de ambiente
- **Suporte a Redis**: Opção de usar Redis para armazenamento distribuído de contadores

## Arquitetura

O sistema de Rate Limiter é composto pelos seguintes componentes principais:

### 1. Middleware HTTP

O componente `middleware` atua como um interceptador de requisições HTTP, aplicando as regras de rate limiting antes de passar a requisição para o handler principal. Ele extrai o endereço IP e o token de API (se presente) da requisição e consulta o avaliador de políticas para determinar os limites aplicáveis.

### 2. Avaliador de Políticas (Evaluator)

O `Evaluator` determina qual política de limitação deve ser aplicada com base no IP e/ou token da requisição. Ele pode carregar configurações específicas por token a partir de variáveis de ambiente ou usar valores padrão configurados.

### 3. Limitador (Limiter)

O `Limiter` implementa o algoritmo de janela deslizante e determina se uma requisição deve ser permitida ou bloqueada. Ele rastreia o número de requisições em um período de tempo e aplica bloqueios temporários quando os limites são excedidos.

### 4. Armazenamento (Store)

O componente `Store` é responsável por armazenar os contadores de requisições e informações de bloqueio. O sistema suporta dois tipos de armazenamento:

- **MemStore**: Armazenamento em memória para ambientes de desenvolvimento ou serviços standalone
- **RedisStore**: Armazenamento baseado em Redis para ambientes distribuídos

### Fluxo de Funcionamento

1. Uma requisição HTTP chega ao servidor
2. O middleware extrai o IP e o token (se presente)
3. O avaliador de políticas determina os limites aplicáveis
4. O limitador verifica se o IP/token já está bloqueado
5. Se não estiver bloqueado, o limitador incrementa o contador e verifica se o limite foi excedido
6. Se o limite for excedido, um bloqueio temporário é aplicado
7. Se a requisição for permitida, ela é passada para o handler principal
8. Se for bloqueada, uma resposta 429 (Too Many Requests) é retornada com um cabeçalho Retry-After

## Configuração

O Rate Limiter pode ser configurado através de variáveis de ambiente, permitindo ajustes fáceis sem necessidade de recompilar o código. Abaixo estão as principais opções de configuração:

### Configurações Básicas

| Variável de Ambiente | Descrição | Valor Padrão |
|----------------------|-----------|-------------|
| `DEFAULT_IP_LIMIT_RPS` | Limite de requisições por segundo para IPs | 5           |
| `DEFAULT_TOKEN_LIMIT_RPS` | Limite de requisições por segundo para tokens | 10          |
| `DEFAULT_IP_BLOCK_TTL` | Duração do bloqueio para IPs que excedem o limite | 5m          |
| `DEFAULT_TOKEN_BLOCK_TTL` | Duração do bloqueio para tokens que excedem o limite | 1m          |
| `HEADER_TOKEN_NAME` | Nome do cabeçalho HTTP que contém o token de API | API_KEY     |

### Configurações de Redis

| Variável de Ambiente | Descrição | Valor Padrão |
|----------------------|-----------|--------------|
| `REDIS_ADDR` | Endereço do servidor Redis | localhost:6379 |
| `REDIS_DB` | Número do banco de dados Redis | 0 |
| `REDIS_PASS` | Senha do servidor Redis | "" (vazio) |

### Configurações Específicas por Token

É possível definir limites específicos para tokens individuais usando as seguintes variáveis de ambiente:

| Variável de Ambiente | Descrição | Exemplo |
|----------------------|-----------|---------|
| `TOKEN_LIMIT_<TOKEN>` | Limite de RPS para um token específico | `TOKEN_LIMIT_ABC123=50` |
| `TOKEN_TTL_<TOKEN>` | Duração do bloqueio para um token específico | `TOKEN_TTL_ABC123=2m` |

Observação: O nome do token na variável de ambiente deve estar em maiúsculas.

## Recursos Avançados

### Algoritmo de Janela Deslizante

O Rate Limiter utiliza um algoritmo de janela deslizante (sliding window) para contabilizar as requisições. Este algoritmo oferece maior precisão em comparação com algoritmos simples de contagem fixa, pois considera o tempo exato de cada requisição dentro da janela de tempo.

A implementação armazena timestamps das requisições agrupados por segundo, permitindo:

1. Contabilizar com precisão o número de requisições em uma janela de tempo
2. Descartar automaticamente requisições antigas que saem da janela
3. Evitar o problema de "borda da janela" presente em algoritmos mais simples

### Personalização do Avaliador de Políticas

O sistema foi projetado com interfaces que permitem implementar avaliadores de políticas personalizados. A implementação padrão (`envEvaluator`) usa variáveis de ambiente, mas você pode criar implementações alternativas que:

- Carreguem configurações de um banco de dados
- Implementem políticas baseadas em outros fatores além de IP e token
- Apliquem regras de negócio específicas para determinar limites

Para criar um avaliador personalizado, implemente a interface `Evaluator`:

```go
type Evaluator interface {
    ResolvePolicy(ctx context.Context, ip, token string) (*Policy, error)
}
```

### Armazenamento Personalizado

Além dos armazenamentos `MemStore` e `RedisStore` incluídos, você pode implementar armazenamentos personalizados para outros backends, como:

- Bancos de dados SQL
- Serviços de cache distribuído como Memcached
- Sistemas de armazenamento de chave-valor como etcd

Para criar um armazenamento personalizado, implemente a interface `Store`:

```go
type Store interface {
    IncrAndGetWindow(ctx context.Context, key string, now time.Time, window time.Duration) (int64, error)
    GetBanTTL(ctx context.Context, banKey string) (time.Duration, error)
    SetBan(ctx context.Context, banKey string, ttl time.Duration) error
    Close() error
}
```

### Integração com Sistemas de Monitoramento

Para monitorar o comportamento do Rate Limiter em produção, considere:

1. Adicionar métricas para rastrear:
   - Número de requisições permitidas/bloqueadas
   - Distribuição de requisições por IP/token
   - Duração dos bloqueios aplicados

2. Implementar logs detalhados para depuração:
   - Registrar quando limites são excedidos
   - Registrar quando bloqueios são aplicados/expirados

3. Integrar com sistemas de alerta para detectar:
   - Picos anormais de tráfego
   - Tentativas de abuso por IPs ou tokens específicos

## Executando o Projeto

Para instruções detalhadas sobre como executar o projeto, configurar o ambiente e executar testes, consulte o [Guia de Uso](docs/USAGE.md).