package services

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// go:embed instrui o compilador a embutir o arquivo HTML no binário.
// Assim não precisamos distribuir arquivos estáticos separadamente.
//
//go:embed dashboard.html
var dashboardHTML string

// uma garante que o gerador de pacientes só inicia uma vez,
// mesmo que o botão "Iniciar" seja clicado várias vezes.
var uma sync.Once

// IniciarServidor sobe o servidor HTTP na porta 8080.
// Roda numa goroutine para não bloquear o main.
func IniciarServidor(stats *Estatisticas, iniciar func()) {

	// GET / — serve a página do dashboard
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, dashboardHTML)
	})

	// GET /eventos — Server-Sent Events: envia um snapshot a cada 500ms.
	// O navegador consome isso com EventSource e atualiza a tela em tempo real.
	http.HandleFunc("/eventos", func(w http.ResponseWriter, r *http.Request) {
		servirEventos(w, r, stats)
	})

	// POST /iniciar — dispara o gerador de pacientes uma única vez.
	// sync.Once garante que chamadas repetidas não reiniciam a simulação.
	http.HandleFunc("/iniciar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		uma.Do(iniciar)
		w.WriteHeader(http.StatusOK)
	})

	fmt.Println("Dashboard web disponível em: http://localhost:8080")

	go func() {
		if err := http.ListenAndServe(":8080", nil); err != nil {
			fmt.Println("Erro no servidor web:", err)
		}
	}()
}

func servirEventos(w http.ResponseWriter, r *http.Request, stats *Estatisticas) {

	// Headers obrigatórios para SSE funcionar no navegador
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming não suportado", http.StatusInternalServerError)
		return
	}

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {

		// Quando o cliente fecha o navegador, o contexto é cancelado
		case <-r.Context().Done():
			return

		case <-ticker.C:
			snap := stats.SnapshotEstado()
			dados, err := json.Marshal(snap)
			if err != nil {
				continue
			}
			// Formato SSE: "data: <json>\n\n"
			fmt.Fprintf(w, "data: %s\n\n", dados)
			flusher.Flush()
		}
	}
}
