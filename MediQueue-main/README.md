# MediQueue

Simulador de fila de pronto-socorro hospitalar em Go. Demonstra concorrência com goroutines, channels e mutexes numa situação realista: pacientes chegam com diferentes prioridades e são atendidos por três atendentes simultâneos.

## O que o sistema faz

- Gera 20 pacientes com prioridades aleatórias (Emergência / Urgente / Normal)
- Distribui cada paciente no channel correto
- Uma fila prioritária (`FilaPrioritaria`) faz fan-in dos três channels numa única fila, sempre servindo Emergência antes de Urgente, e Urgente antes de Normal
- Três atendentes rodam em paralelo, cada um como uma goroutine
- Painel no terminal atualiza a cada segundo
- Dashboard web atualiza em tempo real via Server-Sent Events (SSE)

## Como rodar

```bash
cd MediQueue-main
go run .
```

Abra o dashboard em **http://localhost:8080** e clique em **Iniciar Simulação**.

### Com MongoDB (opcional)

Crie um arquivo `.env` na raiz do projeto:

```
MONGO_URI=mongodb+srv://usuario:senha@cluster.mongodb.net/
```

Se o arquivo não existir ou a conexão falhar, o sistema continua rodando normalmente — apenas sem persistir os atendimentos.

Quando conectado, cada atendimento concluído gera um documento na collection `atendimentos`:

```json
{
  "nome": "Maria",
  "prioridade": 1,
  "tempo_espera_s": 3.4,
  "tempo_atendimento_s": 2,
  "atendente_id": 2,
  "timestamp": "2025-06-18T10:30:00Z"
}
```

### Verificar race conditions

```bash
go run -race .
```

## Conceitos de Go demonstrados

| Conceito | Onde |
|---|---|
| **Goroutines** | `main.go` — painel, fila, 3 atendentes e gerador rodam em paralelo |
| **Channels** | `emergencia`, `urgente`, `normal` e `filaCentral` — comunicação entre goroutines |
| **Select** | `fila.go` — selects aninhados implementam prioridade sem bibliotecas externas |
| **sync.Mutex** | `estatisticas.go` — protege o estado compartilhado contra race conditions |
| **sync.WaitGroup** | `main.go` — aguarda os 3 atendentes terminarem |
| **sync.Once** | `web.go` — garante que o gerador inicia uma única vez |
| **go:embed** | `web.go` — HTML embutido no binário em tempo de compilação |
| **SSE (Server-Sent Events)** | `web.go` — push de dados do servidor para o browser sem WebSocket |
| **Goroutine em background** | `atendimento.go` — insert no MongoDB não bloqueia o atendimento |
