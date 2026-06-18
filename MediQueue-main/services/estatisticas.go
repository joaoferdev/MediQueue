package services

import "sync"

// Estatisticas guarda todo o estado compartilhado entre goroutines.
// O sync.Mutex embutido protege todos os campos — o mesmo padrão de Lock/Unlock
// que já usávamos, agora cobrindo também os contadores da fila e o status dos atendentes
// (que antes eram variáveis globais sem proteção).
type Estatisticas struct {
	// Pacientes aguardando em cada fila
	EmergenciaCount int
	UrgenteCount    int
	NormalCount     int

	// O que cada atendente está fazendo no momento (índice = id - 1)
	AtendentesStatus [3]string

	// Totais de atendimentos concluídos
	TotalAtendidos int
	Emergencia     int
	Urgente        int
	Normal         int

	// Soma dos tempos de espera para calcular a média
	SomaEspera float64

	sync.Mutex
}

// Snapshot é uma cópia por valor do estado num instante de tempo.
// Por ser uma cópia (não ponteiro), é seguro ler sem nenhum lock.
type Snapshot struct {
	EmergenciaCount  int
	UrgenteCount     int
	NormalCount      int
	AtendentesStatus [3]string
	TotalAtendidos   int
	Emergencia       int
	Urgente          int
	Normal           int
	TempoEsperaMedio float64
}

// SnapshotEstado retorna uma cópia thread-safe do estado atual.
// Usada pelo painel e pelo dashboard web para ler sem risco de race condition.
func (e *Estatisticas) SnapshotEstado() Snapshot {
	e.Lock()
	defer e.Unlock()

	var media float64
	if e.TotalAtendidos > 0 {
		media = e.SomaEspera / float64(e.TotalAtendidos)
	}

	return Snapshot{
		EmergenciaCount:  e.EmergenciaCount,
		UrgenteCount:     e.UrgenteCount,
		NormalCount:      e.NormalCount,
		AtendentesStatus: e.AtendentesStatus, // [3]string é copiado por valor
		TotalAtendidos:   e.TotalAtendidos,
		Emergencia:       e.Emergencia,
		Urgente:          e.Urgente,
		Normal:           e.Normal,
		TempoEsperaMedio: media,
	}
}
