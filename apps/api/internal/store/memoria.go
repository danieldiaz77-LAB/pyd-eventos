package store

import (
	"cmp"
	"context"
	"slices"
	"sync"
)

// Memoria guarda los datos en el proceso: se pierden al reiniciar la API. Un
// solo candado protege todo, así que cada escritura se ve completa o no se ve.
type Memoria struct {
	mu      sync.RWMutex
	eventos map[string]*registro
}

// registro es un evento con lo que cuelga de él.
type registro struct {
	evento Evento
}

var _ Store = (*Memoria)(nil)

// NuevaMemoria crea un almacén vacío.
func NuevaMemoria() *Memoria {
	return &Memoria{eventos: map[string]*registro{}}
}

// leer busca el evento y ejecuta la lectura con el candado compartido.
func (m *Memoria) leer(id string, lectura func(*registro)) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, existe := m.eventos[id]
	if !existe {
		return ErrEventoNoExiste
	}
	lectura(r)
	return nil
}

// escribir busca el evento y ejecuta la escritura con el candado exclusivo.
func (m *Memoria) escribir(id string, escritura func(*registro) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, existe := m.eventos[id]
	if !existe {
		return ErrEventoNoExiste
	}
	return escritura(r)
}

func (m *Memoria) CrearEvento(_ context.Context, evento Evento) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.eventos[evento.ID] = &registro{evento: evento}
	return nil
}

// ListarEventos ordena por fecha de inicio, del más reciente al más antiguo. El
// id desempata para que el orden no cambie entre consultas.
func (m *Memoria) ListarEventos(_ context.Context, estado string) ([]Evento, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	eventos := make([]Evento, 0, len(m.eventos))
	for _, r := range m.eventos {
		if estado == "" || r.evento.Estado == estado {
			eventos = append(eventos, r.evento)
		}
	}
	slices.SortFunc(eventos, func(a, b Evento) int {
		return cmp.Or(b.FechaInicio.Compare(a.FechaInicio), cmp.Compare(a.ID, b.ID))
	})
	return eventos, nil
}

func (m *Memoria) ObtenerEvento(_ context.Context, id string) (Evento, error) {
	var evento Evento
	err := m.leer(id, func(r *registro) { evento = r.evento })
	return evento, err
}

func (m *Memoria) ActualizarEvento(_ context.Context, id string, cambiar func(Evento) (Evento, error)) (Evento, error) {
	var evento Evento
	err := m.escribir(id, func(r *registro) error {
		nuevo, err := cambiar(r.evento)
		if err != nil {
			return err
		}
		r.evento, evento = nuevo, nuevo
		return nil
	})
	return evento, err
}
