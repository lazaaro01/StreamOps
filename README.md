# StreamOps

Plataforma de Streaming Resiliente - Simulador de Operacoes

StreamOps e uma plataforma educacional e de demonstracao focada em resiliencia de sistemas distribuidos. O objetivo principal e simular um ambiente de producao onde servicos podem falhar, ser monitorados, recuperados automaticamente e analisados em tempo real.

## Arquitetura

```
streamops/
  api-gateway/         - Gateway central (Golang + Fiber) na porta 8080
  catalog-service/     - Servico de catalogo de filmes (porta 8081)
  stream-service/      - Servico de streaming (porta 8082)
  recommendation-service/ - Servico de recomendacoes (porta 8083)
  event-service/       - Servico de eventos com PostgreSQL (porta 8084)
  monitoring-service/  - Monitoramento a cada 5s (porta 8085)
  recovery-service/    - Recuperacao automatica (porta 8086)
  frontend/            - Dashboard Vue 3 + TypeScript (porta 3000)
  prometheus/          - Configuracao do Prometheus
  grafana/             - Dashboards do Grafana
```

### Fluxo de Recuperacao

1. Operador desliga um servico pelo dashboard
2. Servico passa para estado OFFLINE
3. Monitoring Service detecta a falha apos 2 health checks falhos
4. Evento SERVICE_DOWN e registrado no Event Service
5. Recovery Service detecta o evento (polling a cada 3s)
6. Recovery Service inicia recuperacao (delay configuravel)
7. Servico retorna para ONLINE via endpoint `__recover`
8. Monitoring Service detecta a recuperacao
9. Evento SERVICE_UP e registrado
10. Dashboard atualiza automaticamente

## Requisitos

- Docker e Docker Compose
- Go 1.22+ (para desenvolvimento local)
- Node.js 18+ (para desenvolvimento local do frontend)

## Como Rodar

### Com Docker Compose (recomendado)

```bash
# Clone o repositorio
cd streamops

# Construir frontend
cd frontend
npm install
npm run build
cd ..

# Iniciar todos os servicos
docker compose up --build

# Acessar:
# - Dashboard: http://localhost:3000
# - API Gateway: http://localhost:8080
# - Prometheus: http://localhost:9090
# - Grafana: http://localhost:3001 (admin/admin)
```

### Desenvolvimento Local (sem Docker)

1. **Banco de Dados**

```bash
docker run -d --name streamops-postgres \
  -e POSTGRES_DB=streamops \
  -e POSTGRES_USER=streamops \
  -e POSTGRES_PASSWORD=streamops123 \
  -p 5432:5432 postgres:16-alpine

docker run -d --name streamops-redis \
  -p 6379:6379 redis:7-alpine
```

2. **Servicos Go** (comando unico)

```powershell
.\run-backend.ps1
```

Para parar todos:

```powershell
.\run-backend.ps1 -Stop
```

O script inicia todos os 7 servicos em background, configura as variaveis de ambiente automaticamente e salva logs em `.\logs\`.

3. **Frontend**

```bash
cd frontend
npm install
npm run dev
# Acessar: http://localhost:3000
```

## Endpoints da API

### API Gateway (http://localhost:8080)

| Metodo | Rota | Descricao |
|--------|------|-----------|
| GET | /api/services | Lista todos os servicos com status |
| GET | /api/services/:name | Detalhes de um servico |
| POST | /api/services/:name/toggle | Liga/Desliga um servico |
| POST | /api/services/:name/recover | Forca recuperacao |
| POST | /api/services/:name/simulate/latency?ms=2000 | Simula lentidao |
| POST | /api/services/:name/simulate/error | Simula erro |
| POST | /api/services/:name/simulate/reset | Reseta servico |
| GET | /api/events | Lista eventos |
| GET | /api/events/:id | Detalhe do evento |
| GET | /api/movies | Lista filmes |
| GET | /api/movies/:id | Detalhe do filme |
| GET | /api/stream/:movieId | Simula streaming |
| GET | /api/recommendations/:userId | Recomendacoes |
| GET | /api/monitoring/status | Status do monitoramento |
| GET | /api/monitoring/metrics | Metricas de monitoramento |
| GET | /api/recovery/log | Log de recuperacoes |

### Health Checks (todos os servicos)

Cada servico expoe `GET /health`:

```json
{
  "name": "catalog-service",
  "status": "ONLINE",
  "uptime": 1234,
  "lastCheck": "2026-06-21T12:00:00Z"
}
```

### Endpoints Internos

Cada servico expoe endpoints de simulacao:

| Metodo | Rota | Descricao |
|--------|------|-----------|
| POST | /__toggle | Alterna entre ONLINE/OFFLINE |
| POST | /__recover | Recupera servico |
| POST | /__simulate/latency?ms=2000 | Adiciona delay |
| POST | /__simulate/error | Ativa modo erro |
| POST | /__simulate/reset | Reseta para normal |

## Estados dos Servicos

| Estado | Descricao |
|--------|-----------|
| ONLINE | Servico funcionando normalmente |
| OFFLINE | Servico indisponivel |
| RECOVERING | Servico em recuperacao |
| DEGRADED | Servico com lentidao ou erros |

## Tipos de Eventos

| Tipo | Descricao |
|------|-----------|
| SERVICE_UP | Servico ficou online |
| SERVICE_DOWN | Servico ficou offline |
| SERVICE_RECOVERING | Recuperacao iniciada |
| SERVICE_RECOVERED | Servico recuperado |
| SERVICE_RESTARTED | Servico reiniciado |
| LATENCY_SIMULATION | Simulacao de lentidao |
| ERROR_SIMULATION | Simulacao de erro |
| OPERATOR_ACTION | Acao do operador |

## Variaveis de Ambiente

### Servicos Go

| Variavel | Descricao | Default |
|----------|-----------|---------|
| PORT | Porta do servico | 8080-8086 |
| EVENT_SERVICE_URL | URL do Event Service | http://localhost:8084 |
| DB_HOST | Host do PostgreSQL | localhost |
| DB_PORT | Porta do PostgreSQL | 5432 |
| DB_USER | Usuario do banco | streamops |
| DB_PASSWORD | Senha do banco | streamops123 |
| DB_NAME | Nome do banco | streamops |
| REDIS_URL | URL do Redis | localhost:6379 |
| CHECK_INTERVAL | Intervalo de health check (s) | 5 |
| RECOVERY_DELAY | Delay de recuperacao (s) | 3 |

## Testando Resiliencia

1. Acesse o dashboard em http://localhost:3000
2. Clique em "Desligar" em qualquer servico
3. Observe:
   - O servico muda para OFFLINE
   - Monitoring detecta a falha em ~10s
   - Um evento SERVICE_DOWN e registrado
   - Recovery inicia a recuperacao automatica
   - Servico volta a ONLINE
   - Evento SERVICE_RECOVERED e registrado
4. Use "Lentidao" para simular degradacao
5. Use "Erro" para simular falhas internas

## Stack Tecnologica

- **Backend**: Golang, Fiber v2
- **Frontend**: Vue 3, TypeScript, Tailwind CSS
- **Banco**: PostgreSQL 16
- **Cache**: Redis 7
- **Observabilidade**: Prometheus, Grafana
- **Infra**: Docker, Docker Compose
