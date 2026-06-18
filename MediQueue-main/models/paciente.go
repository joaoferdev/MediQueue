package models

import "time"

type Paciente struct {
	ID          int
	Nome        string
	Prioridade  int
	HoraEntrada time.Time
}
