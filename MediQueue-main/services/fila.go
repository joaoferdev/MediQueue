package services

import (
	"time"

	"mediqueue/models"
)

func FilaPrioritaria(
	emergencia,
	urgente,
	normal <-chan models.Paciente,
) <-chan models.Paciente {

	out := make(chan models.Paciente)

	go func() {

		defer close(out)

		for {

			select {

			case p, ok := <-emergencia:

				if ok {
					out <- p
				} else {
					emergencia = nil
				}

			default:

				select {

				case p, ok := <-urgente:

					if ok {
						out <- p
					} else {
						urgente = nil
					}

				default:

					select {

					case p, ok := <-normal:

						if ok {
							out <- p
						} else {
							normal = nil
						}

					default:

						if emergencia == nil &&
							urgente == nil &&
							normal == nil {
							return
						}

						time.Sleep(100 * time.Millisecond)
					}
				}
			}
		}
	}()

	return out
}
