package services

import (
	"fmt"
	"time"

	"github.com/fatih/color"
)

func LimparTela() {
	fmt.Print("\033[H\033[2J")
}

// Painel desenha o terminal a cada 1 segundo.
// O canal done é fechado pelo main quando a simulação termina,
// fazendo o painel parar sem imprimir depois de "Sistema encerrado".
func Painel(stats *Estatisticas, done <-chan struct{}) {

	cyan := color.New(color.FgCyan).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		// select com ticker: reage ao done imediatamente, sem precisar esperar o Sleep
		select {

		case <-done:
			return

		case <-ticker.C:

			// SnapshotEstado() faz o Lock internamente e retorna uma cópia —
			// o painel nunca lê campos "crus" do struct, sempre via snapshot.
			snap := stats.SnapshotEstado()

			LimparTela()

			fmt.Println("========================================")
			fmt.Println(cyan("          MEDIQUEUE HOSPITAL"))
			fmt.Println("========================================")

			fmt.Println("\nFILA ATUAL:")
			fmt.Println(red("Emergência:"), snap.EmergenciaCount)
			fmt.Println(yellow("Urgente:   "), snap.UrgenteCount)
			fmt.Println(green("Normal:    "), snap.NormalCount)

			fmt.Println("\nATENDENTES:")
			for i, status := range snap.AtendentesStatus {
				if status == "" {
					status = "Livre"
				}
				fmt.Printf("Atendente %d -> %s\n", i+1, status)
			}

			fmt.Println("\nESTATÍSTICAS:")
			fmt.Println("Pacientes atendidos:", snap.TotalAtendidos)
			fmt.Println("Emergência atendidos:", snap.Emergencia)
			fmt.Println("Urgente atendidos:", snap.Urgente)
			fmt.Println("Normal atendidos:", snap.Normal)
			fmt.Printf("Tempo médio de espera: %.1fs\n", snap.TempoEsperaMedio)

			fmt.Println("\n========================================")
			fmt.Println("Dashboard web: http://localhost:8080")
		}
	}
}
