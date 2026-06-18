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

		switch prioridade {

		case 1:
			emergencia <- paciente
			EmergenciaCount++

		case 2:
			urgente <- paciente
			UrgenteCount++

		case 3:
			normal <- paciente
			NormalCount++
		}
	}

	close(emergencia)
	close(urgente)
	close(normal)
}
