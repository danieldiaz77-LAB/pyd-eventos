// Package store guarda y lee los datos de los eventos. No tiene reglas de
// negocio: cuando una escritura depende de una regla, la recibe como función y
// la ejecuta con el evento bloqueado.
package store

import (
	"context"
	"errors"
	"time"
)

// Estados de un evento.
const (
	EstadoPlanificado = "planificado"
	EstadoEnCurso     = "en_curso"
	EstadoCerrado     = "cerrado"
)

// Evento es una feria o evento de la tienda. Las fechas son días, sin hora, y
// FondoInicial va en pesos.
type Evento struct {
	ID            string
	Nombre        string
	Lugar         string
	FechaInicio   time.Time
	FechaFin      time.Time
	FondoInicial  int64
	Estado        string
	CreadoEn      time.Time
	ActualizadoEn time.Time
}

// Gasto es un gasto de un evento. Monto va en pesos.
type Gasto struct {
	ID           string
	Tipo         string
	Concepto     string
	Monto        int64
	PagadoDeCaja bool
	CreadoEn     time.Time
}

// Mercaderia son las unidades de un producto que se llevaron al evento y las que
// volvieron. El producto pertenece al servicio de Productos.
type Mercaderia struct {
	ProductoID string
	Cargada    int64
	Devuelta   int64
}

// Errores cuando no se encuentra lo que se busca.
var (
	ErrEventoNoExiste = errors.New("el evento no existe")
	ErrGastoNoExiste  = errors.New("el gasto no existe")
)

// Store es todo lo que el service necesita para guardar y leer. Memoria lo
// implementa en este PR; PostgreSQL la reemplaza en el siguiente.
type Store interface {
	CrearEvento(ctx context.Context, evento Evento) error
	// ListarEventos devuelve los del estado dado, o todos si viene vacío.
	ListarEventos(ctx context.Context, estado string) ([]Evento, error)
	ObtenerEvento(ctx context.Context, id string) (Evento, error)
	// ActualizarEvento guarda lo que devuelve cambiar. Si cambiar falla, el
	// evento queda como estaba. Nadie más escribe el evento mientras tanto.
	ActualizarEvento(ctx context.Context, id string, cambiar func(Evento) (Evento, error)) (Evento, error)

	// Las escrituras de aquí abajo ejecutan permitir con el evento bloqueado y,
	// si falla, no guardan nada.

	// ListarGastos los devuelve en el orden en que se registraron.
	ListarGastos(ctx context.Context, eventoID string) ([]Gasto, error)
	AgregarGasto(ctx context.Context, eventoID string, gasto Gasto, permitir func(Evento) error) error
	EliminarGasto(ctx context.Context, eventoID, gastoID string, permitir func(Evento) error) error

	// ListarMercaderia la devuelve ordenada por producto.
	ListarMercaderia(ctx context.Context, eventoID string) ([]Mercaderia, error)
	// GuardarMercaderia crea o reemplaza la línea del producto en el evento.
	GuardarMercaderia(ctx context.Context, eventoID string, linea Mercaderia, permitir func(Evento) error) error
}
