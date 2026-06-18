package services

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"mediqueue/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func Atender(
	id int,
	fila <-chan models.Paciente,
	wg *sync.WaitGroup,
	stats *Estatisticas,
	colecao *mongo.Collection,
) {
	defer wg.Done()

	for paciente := range fila {

		tempoEspera := time.Since(paciente.HoraEntrada).Seconds()

		// Marca o atendente como ocupado e retira o paciente do contador da fila.
		// Lock necessário pois AtendentesStatus e os contadores são lidos pelo painel e pelo web.
		stats.Lock()
		stats.AtendentesStatus[id-1] = paciente.Nome
		switch paciente.Prioridade {
		case 1:
			stats.EmergenciaCount--
		case 2:
			stats.UrgenteCount--
		case 3:
			stats.NormalCount--
		}
		stats.Unlock()

		fmt.Printf(
			"\nAtendente %d iniciou atendimento de %s | Espera: %.2fs\n",
			id,
			paciente.Nome,
			tempoEspera,
		)

		tempoAtendimento := rand.Intn(4) + 1
		time.Sleep(time.Duration(tempoAtendimento) * time.Second)

		fmt.Printf("Atendente %d finalizou atendimento de %s\n", id, paciente.Nome)

		// Libera o atendente e acumula as estatísticas.
		// Lock necessário pelo mesmo motivo — múltiplas goroutines escrevem aqui.
		stats.Lock()
		stats.AtendentesStatus[id-1] = "Livre"
		stats.TotalAtendidos++
		stats.SomaEspera += tempoEspera
		switch paciente.Prioridade {
		case 1:
			stats.Emergencia++
		case 2:
			stats.Urgente++
		case 3:
			stats.Normal++
		}
		stats.Unlock()

		// Persiste no MongoDB em background se o banco estiver disponível.
		// Roda numa goroutine separada para não travar o atendimento.
		if colecao != nil {
			go salvarAtendimento(colecao, paciente, id, tempoEspera, tempoAtendimento)
		}
	}
}

func salvarAtendimento(
	col *mongo.Collection,
	p models.Paciente,
	atendenteID int,
	espera float64,
	atendimento int,
) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	doc := bson.D{
		{Key: "nome", Value: p.Nome},
		{Key: "prioridade", Value: p.Prioridade},
		{Key: "tempo_espera_s", Value: espera},
		{Key: "tempo_atendimento_s", Value: atendimento},
		{Key: "atendente_id", Value: atendenteID},
		{Key: "timestamp", Value: time.Now()},
	}

	_, err := col.InsertOne(ctx, doc)
	if err != nil {
		fmt.Printf("aviso: erro ao salvar no mongo: %v\n", err)
	}
}
