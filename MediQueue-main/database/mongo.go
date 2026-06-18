package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ConectarMongo tenta conectar ao MongoDB Atlas.
// Retorna nil, nil se MONGO_URI não estiver definida — o sistema continua rodando sem banco.
func ConectarMongo() (*mongo.Client, error) {

	// Tenta carregar o .env mas ignora o erro caso o arquivo não exista.
	// Assim o sistema não trava quando rodado sem arquivo de configuração.
	_ = godotenv.Load()

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		return nil, fmt.Errorf("MONGO_URI não definida — rodando sem MongoDB")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	if err = client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	fmt.Println("✅ Conectado ao MongoDB Atlas!")
	return client, nil
}
