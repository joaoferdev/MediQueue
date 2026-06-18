package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"mediqueue/database"
	"mediqueue/models"
	"mediqueue/services"
)

func main() {

	client, err := database.ConectarMongo()

	if err != nil {
		panic(err)
	}

	defer client.Disconnect(nil)

	rand.Seed(time.Now().UnixNano())

	emergencia := make(chan models.Paciente, 20)
	urgente := make(chan models.Paciente, 20)
	normal := make(chan models.Paciente, 20)

	stats := &services.Estatisticas{}

	go services.Painel(stats)

	filaCentral := services.FilaPrioritaria(
		emergencia,
		urgente,
		normal,
	)

	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {

		wg.Add(1)

		go services.Atender(
			i,
			filaCentral,
			&wg,
			stats,
		)
	}

	go services.GerarPacientes(
		emergencia,
		urgente,
		normal,
	)

	wg.Wait()

	fmt.Println("\nSistema encerrado.")
}
