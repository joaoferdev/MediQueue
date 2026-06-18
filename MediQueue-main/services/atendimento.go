package services

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"mediqueue/models"
)

func Atender(
	id int,
	fila <-chan models.Paciente,
	wg *sync.WaitGroup,
	stats *Estatisticas,
) {
	defer wg.Done()

	for paciente := range fila {

		AtendentesStatus[id-1] = paciente.Nome

		switch paciente.Prioridade {
		case 1:
			EmergenciaCount--
		case 2:
			UrgenteCount--
		case 3:
			NormalCount--
		}

		tempoEspera := time.Since(paciente.HoraEntrada).Seconds()

		fmt.Printf(
			"\nAtendente %d iniciou atendimento de %s | Espera: %.2fs\n",
			id,
			paciente.Nome,
			tempoEspera,
		)

		tempoAtendimento := rand.Intn(4) + 1

		time.Sleep(time.Duration(tempoAtendimento) * time.Second)

		fmt.Printf(
			"Atendente %d finalizou atendimento de %s\n",
			id,
			paciente.Nome,
		)

		stats.Lock()

		stats.TotalAtendidos++

		switch paciente.Prioridade {

		case 1:
			stats.Emergencia++

		case 2:
			stats.Urgente++

		case 3:
			stats.Normal++
		}

		stats.Unlock()

		AtendentesStatus[id-1] = "Livre"
	}
}
