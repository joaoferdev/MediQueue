package services

import (
	"fmt"
	"time"

	"github.com/fatih/color"
)

func LimparTela() {
	fmt.Print("\033[H\033[2J")
}

func Painel(stats *Estatisticas) {

	cyan := color.New(color.FgCyan).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()

	for {

		LimparTela()

		fmt.Println("========================================")
		fmt.Println(cyan("          MEDIQUEUE HOSPITAL"))
		fmt.Println("========================================")

		fmt.Println("\nFILA ATUAL:")
		fmt.Println(red("Emergência:"), EmergenciaCount)
		fmt.Println(yellow("Urgente:   "), UrgenteCount)
		fmt.Println(green("Normal:    "), NormalCount)

		fmt.Println("\nATENDENTES:")

		for i, status := range AtendentesStatus {

			if status == "" {
				status = "Livre"
			}

			fmt.Printf("Atendente %d -> %s\n", i+1, status)
		}

		stats.Lock()

		fmt.Println("\nESTATÍSTICAS:")
		fmt.Println("Pacientes atendidos:", stats.TotalAtendidos)
		fmt.Println("Emergência atendidos:", stats.Emergencia)
		fmt.Println("Urgente atendidos:", stats.Urgente)
		fmt.Println("Normal atendidos:", stats.Normal)

		stats.Unlock()

		fmt.Println("\n========================================")

		time.Sleep(1 * time.Second)
	}
}
