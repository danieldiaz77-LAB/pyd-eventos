package store

import (
	"cmp"
	"context"
	"maps"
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
	evento     Evento
	gastos     []Gasto
	mercaderia map[string]Mercaderia // por producto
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
	m.eventos[evento.ID] = &registro{evento: evento, mercaderia: map[string]Mercaderia{}}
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

func (m *Memoria) ListarGastos(_ context.Context, eventoID string) ([]Gasto, error) {
	var gastos []Gasto
	err := m.leer(eventoID, func(r *registro) { gastos = slices.Clone(r.gastos) })
	return gastos, err
}

func (m *Memoria) AgregarGasto(_ context.Context, eventoID string, gasto Gasto, permitir func(Evento) error) error {
	return m.escribir(eventoID, func(r *registro) error {
		if err := permitir(r.evento); err != nil {
			return err
		}
		r.gastos = append(r.gastos, gasto)
		return nil
	})
}

func (m *Memoria) EliminarGasto(_ context.Context, eventoID, gastoID string, permitir func(Evento) error) error {
	return m.escribir(eventoID, func(r *registro) error {
		if err := permitir(r.evento); err != nil {
			return err
		}
		posicion := slices.IndexFunc(r.gastos, func(g Gasto) bool { return g.ID == gastoID })
		if posicion < 0 {
			return ErrGastoNoExiste
		}
		r.gastos = slices.Delete(r.gastos, posicion, posicion+1)
		return nil
	})
}

func (m *Memoria) ListarMercaderia(_ context.Context, eventoID string) ([]Mercaderia, error) {
	var lineas []Mercaderia
	err := m.leer(eventoID, func(r *registro) {
		lineas = slices.SortedFunc(maps.Values(r.mercaderia), func(a, b Mercaderia) int {
			return cmp.Compare(a.ProductoID, b.ProductoID)
		})
	})
	return lineas, err
}

func (m *Memoria) GuardarMercaderia(_ context.Context, eventoID string, linea Mercaderia, permitir func(Evento) error) error {
	return m.escribir(eventoID, func(r *registro) error {
		if err := permitir(r.evento); err != nil {
			return err
		}
		r.mercaderia[linea.ProductoID] = linea
		return nil
	})
}
