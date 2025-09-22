# Guia de Uso do Rate Limiter

Este documento fornece instruções sobre como executar, configurar e testar o serviço de Rate Limiter.

## Requisitos

- Go 1.22 ou superior
- Docker e Docker Compose (opcional, para execução com Redis)

## Executando o Projeto

### Método 1: Execução Direta

Para iniciar o servidor com as configurações padrão:

```bash
go run cmd/server/main.go
```

Isso iniciará o servidor na porta 8080 com as seguintes configurações padrão:
- Limite de 5 requisições por segundo por IP
- Limite de 10 requisições por segundo por token
- Bloqueio de 5 minutos para IPs que excedem o limite
- Bloqueio de 1 minuto para tokens que excedem o limite

### Método 2: Execução com Docker Compose

O projeto inclui um arquivo `docker-compose.yml` que configura o servidor e um Redis:

```bash
# Construir e iniciar os contêineres
make up

# Parar os contêineres
make down
```

## Configuração

### Configuração via Variáveis de Ambiente

Para personalizar os limites:

```bash
export DEFAULT_IP_LIMIT_RPS=5
export DEFAULT_TOKEN_LIMIT_RPS=50
export DEFAULT_IP_BLOCK_TTL=10m
export DEFAULT_TOKEN_BLOCK_TTL=2m
export HEADER_TOKEN_NAME=X-API-KEY
go run cmd/server/main.go
```

### Configuração Específica por Token

Para definir limites específicos para tokens individuais:

```bash
export TOKEN_LIMIT_ABC123=200
export TOKEN_TTL_ABC123=30s
go run cmd/server/main.go
```

### Configuração do Redis

Para usar Redis como armazenamento:

```bash
export REDIS_ADDR=redis:6379
export REDIS_DB=0
export REDIS_PASS=mypassword
go run cmd/server/main.go
```

## Testando o Rate Limiter

### Teste de Limitação por IP

Execute o seguinte comando para testar o rate limiting por IP:

```bash
for i in {1..25}; do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/; done
```

Você verá respostas 200 (OK) até atingir o limite de 5 requisições por segundo, depois respostas 429 (Too Many Requests).

### Teste de Limitação por Token

Execute o seguinte comando para testar o rate limiting por token:

```bash
for i in {1..25}; do curl -s -H "API_KEY: abc123" -o /dev/null -w "%{http_code}\n" http://localhost:8080/; done
```

Você verá respostas 200 (OK) até atingir o limite de 10 requisições por segundo para tokens, depois respostas 429 (Too Many Requests).

### Teste com Múltiplos Tokens

Para testar diferentes tokens com diferentes limites:

```bash
# Configure um limite específico para o token XYZ789
export TOKEN_LIMIT_XYZ789=15

# Execute o servidor
go run cmd/server/main.go

# Em outro terminal, teste o token com limite personalizado
for i in {1..20}; do curl -s -H "API_KEY: XYZ789" -o /dev/null -w "%{http_code}\n" http://localhost:8080/; done
```

## Executando Testes Automatizados

### Testes Unitários

Para executar todos os testes unitários:

```bash
go test ./... -v
```

### Testes de Integração com Redis

Para executar os testes de integração com Redis, certifique-se de que um servidor Redis esteja em execução:

```bash
# Inicie o Redis via Docker
docker run -d -p 6379:6379 redis:7-alpine

# Execute os testes de integração
go test ./internal/store -run TestRedisStore -v
```

## Solução de Problemas

### Erro de Conexão com Redis

Se você encontrar erros de conexão com o Redis:

1. Verifique se o Redis está em execução:
   ```bash
   docker ps | grep redis
   ```

2. Verifique se o endereço e a porta estão corretos:
   ```bash
   export REDIS_ADDR=localhost:6379
   ```

### Limites Não Estão Sendo Aplicados

Se os limites não estiverem sendo aplicados corretamente:

1. Verifique se as variáveis de ambiente estão configuradas corretamente:
   ```bash
   env | grep DEFAULT
   ```

2. Verifique se o cabeçalho do token está correto:
   ```bash
   env | grep HEADER_TOKEN_NAME
   ```

3. Tente limpar o armazenamento (reinicie o servidor ou o Redis)

### Verificando Logs

Para verificar os logs do servidor em execução:

```bash
# Se estiver executando diretamente
go run cmd/server/main.go 2>&1 | tee server.log

# Se estiver usando Docker Compose
docker-compose logs -f app
```
