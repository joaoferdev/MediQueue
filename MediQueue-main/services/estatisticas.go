package services

import "sync"

type Estatisticas struct {
	TotalAtendidos int
	Emergencia     int
	Urgente        int
	Normal         int
	sync.Mutex
}

var (
	AtendentesStatus [3]string

	EmergenciaCount int
	UrgenteCount    int
	NormalCount     int
)
