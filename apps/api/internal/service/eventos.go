package service

import (
	"context"
	"strings"
	"time"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

// Eventos aplica las reglas del negocio sobre un Store.
type Eventos struct {
	store store.Store
}

// Nuevo crea el servicio sobre el almacén dado.
func Nuevo(almacen store.Store) *Eventos {
	return &Eventos{store: almacen}
}

// NuevoEvento son los datos para crear un evento.
type NuevoEvento struct {
	Nombre       string
	Lugar        string
	FechaInicio  time.Time
	FechaFin     time.Time
	FondoInicial int64
}

// CambiosEvento son los datos de un PATCH. Un campo en nil no se cambia.
type CambiosEvento struct {
	Nombre       *string
	Lugar        *string
	FechaInicio  *time.Time
	FechaFin     *time.Time
	FondoInicial *int64
	Estado       *string
}

// CrearEvento guarda un evento nuevo, que siempre nace planificado.
func (s *Eventos) CrearEvento(ctx context.Context, datos NuevoEvento) (store.Evento, error) {
	ahora := time.Now().UTC()
	evento := store.Evento{
		ID:            nuevoID(),
		Nombre:        strings.TrimSpace(datos.Nombre),
		Lugar:         strings.TrimSpace(datos.Lugar),
		FechaInicio:   datos.FechaInicio,
		FechaFin:      datos.FechaFin,
		FondoInicial:  datos.FondoInicial,
		Estado:        store.EstadoPlanificado,
		CreadoEn:      ahora,
		ActualizadoEn: ahora,
	}
	if err := revisarEvento(evento, "fecha_fin"); err != nil {
		return store.Evento{}, err
	}
	return evento, s.store.CrearEvento(ctx, evento)
}

// ListarEventos devuelve los eventos del estado dado, o todos si viene vacío.
func (s *Eventos) ListarEventos(ctx context.Context, estado string) ([]store.Evento, error) {
	return s.store.ListarEventos(ctx, estado)
}

// ObtenerEvento devuelve un evento por su identificador.
func (s *Eventos) ObtenerEvento(ctx context.Context, id string) (store.Evento, error) {
	return s.store.ObtenerEvento(ctx, id)
}

// ActualizarEvento cambia solo los campos enviados. Las reglas se revisan sobre
// el evento como quedaría: mover solo el inicio también puede dejarlo después
// del fin.
func (s *Eventos) ActualizarEvento(ctx context.Context, id string, cambios CambiosEvento) (store.Evento, error) {
	return s.store.ActualizarEvento(ctx, id, func(evento store.Evento) (store.Evento, error) {
		if err := exigirAbierto(evento); err != nil {
			return evento, err
		}
		// El único cambio de estado por aquí es pasar a en curso. Cerrar tendrá
		// su propia operación y no hay vuelta a planificado.
		if err := revisar(regla{
			cambios.Estado == nil || *cambios.Estado == store.EstadoEnCurso,
			"estado", "Solo se puede pasar a en_curso.",
		}); err != nil {
			return evento, err
		}
		if cambios.Nombre != nil {
			evento.Nombre = strings.TrimSpace(*cambios.Nombre)
		}
		if cambios.Lugar != nil {
			evento.Lugar = strings.TrimSpace(*cambios.Lugar)
		}
		// Si las fechas no calzan, el error apunta a la que se envió.
		campoFecha := "fecha_fin"
		if cambios.FechaInicio != nil {
			evento.FechaInicio = *cambios.FechaInicio
			if cambios.FechaFin == nil {
				campoFecha = "fecha_inicio"
			}
		}
		if cambios.FechaFin != nil {
			evento.FechaFin = *cambios.FechaFin
		}
		if cambios.FondoInicial != nil {
			evento.FondoInicial = *cambios.FondoInicial
		}
		if cambios.Estado != nil {
			evento.Estado = *cambios.Estado
		}
		evento.ActualizadoEn = time.Now().UTC()
		return evento, revisarEvento(evento, campoFecha)
	})
}

func revisarEvento(evento store.Evento, campoFecha string) error {
	return revisar(
		regla{evento.Nombre != "", "nombre", "El nombre no puede estar vacío."},
		regla{evento.Lugar != "", "lugar", "El lugar no puede estar vacío."},
		regla{!evento.FechaFin.Before(evento.FechaInicio), campoFecha, "La fecha de fin no puede ser anterior a la de inicio."},
		regla{evento.FondoInicial >= 0, "fondo_inicial", "El fondo inicial no puede ser negativo."},
	)
}
