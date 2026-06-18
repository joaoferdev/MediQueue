package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"mediqueue/database"
	"mediqueue/models"
	"mediqueue/services"

	"go.mongodb.org/mongo-driver/mongo"
)

func main() {

	// Tenta conectar ao MongoDB.
	// Se falhar (sem .env, sem MONGO_URI, sem rede), apenas loga e continua.
	var colecao *mongo.Collection

	client, err := database.ConectarMongo()
	if err != nil {
		log.Printf("⚠️  MongoDB não disponível: %v\n    Rodando apenas em memória.\n", err)
	} else {
		defer client.Disconnect(nil)
		colecao = client.Database("mediqueue").Collection("atendimentos")
	}

	// Channels de prioridade com buffer 20 (um por paciente gerado).
	// Buffer evita que o gerador bloqueie enquanto os atendentes estão ocupados.
	emergencia := make(chan models.Paciente, 20)
	urgente := make(chan models.Paciente, 20)
	normal := make(chan models.Paciente, 20)

	// Struct centralizado que guarda todo o estado compartilhado.
	// O mutex interno protege contra race conditions entre goroutines.
	stats := &services.Estatisticas{}

	// Canal fechado pelo main quando todos os atendimentos terminam,
	// sinalizando ao painel para parar de imprimir.
	done := make(chan struct{})

	go services.Painel(stats, done)

	// FilaPrioritaria faz fan-in dos 3 channels numa única fila,
	// sempre priorizando emergência > urgente > normal.
	filaCentral := services.FilaPrioritaria(emergencia, urgente, normal)

	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go services.Atender(i, filaCentral, &wg, stats, colecao)
	}

	// O gerador só começa quando o usuário clicar "Iniciar" no dashboard.
	// Isso permite mostrar o sistema do zero durante a apresentação.
	iniciar := func() {
		go services.GerarPacientes(emergencia, urgente, normal, stats)
	}

	services.IniciarServidor(stats, iniciar)

	// Aguarda todos os 3 atendentes finalizarem.
	// Eles terminam quando filaCentral fechar, o que acontece após
	// GerarPacientes fechar os 3 channels de entrada.
	wg.Wait()

	// Sinaliza ao painel para parar e aguarda um ciclo para ele processar
	close(done)
	time.Sleep(100 * time.Millisecond)

	fmt.Println("\nSistema encerrado. Todos os pacientes foram atendidos.")
}
