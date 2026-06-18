package services

import (
	"math/rand"
	"time"

	"mediqueue/models"
)

func GerarPacientes(
	emergencia chan<- models.Paciente,
	urgente chan<- models.Paciente,
	normal chan<- models.Paciente,
	stats *Estatisticas,
) {

	nomes := []string{
		"João",
		"Maria",
		"Pedro",
		"Ana",
		"Lucas",
		"Carla",
		"Julia",
		"Rafael",
		"Fernanda",
		"Gabriel",
	}

	for i := 1; i <= 20; i++ {

		time.Sleep(time.Duration(rand.Intn(3)+1) * time.Second)

		prioridade := rand.Intn(3) + 1

		paciente := models.Paciente{
			ID:          i,
			Nome:        nomes[rand.Intn(len(nomes))],
			Prioridade:  prioridade,
			HoraEntrada: time.Now(),
		}

		// Incrementa o contador ANTES de enviar pro channel.
		// Ordem importa: se incrementarmos depois, o atendente pode pegar o paciente
		// e decrementar o counter antes do gerador incrementar, resultando em número negativo.
		switch prioridade {

		case 1:
			stats.Lock()
			stats.EmergenciaCount++
			stats.Unlock()
			emergencia <- paciente

		case 2:
			stats.Lock()
			stats.UrgenteCount++
			stats.Unlock()
			urgente <- paciente

		case 3:
			stats.Lock()
			stats.NormalCount++
			stats.Unlock()
			normal <- paciente
		}
	}

	close(emergencia)
	close(urgente)
	close(normal)
}
