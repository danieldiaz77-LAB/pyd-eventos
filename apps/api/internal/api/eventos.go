package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/service"
	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

// manejadores traduce entre HTTP y el servicio. No decide reglas del negocio.
type manejadores struct {
	servicio *service.Eventos
}

// Evento es la respuesta de las operaciones de eventos.
type Evento struct {
	ID            string    `json:"id" format:"uuid" doc:"Identificador del evento." example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	Nombre        string    `json:"nombre" doc:"Nombre del evento." example:"Feria del Libro de Arte"`
	Lugar         string    `json:"lugar" doc:"Dónde se realiza." example:"Centro Cultural"`
	FechaInicio   string    `json:"fecha_inicio" format:"date" doc:"Primer día del evento." example:"2027-03-10"`
	FechaFin      string    `json:"fecha_fin" format:"date" doc:"Último día del evento." example:"2027-03-12"`
	FondoInicial  int64     `json:"fondo_inicial" doc:"Efectivo con que parte la caja, en pesos." example:"50000"`
	Estado        string    `json:"estado" enum:"planificado,en_curso,cerrado" doc:"Estado del evento. Un evento cerrado no admite cambios." example:"planificado"`
	CreadoEn      time.Time `json:"creado_en" doc:"Cuándo se creó."`
	ActualizadoEn time.Time `json:"actualizado_en" doc:"Cuándo cambiaron por última vez los datos del evento."`
}

// CrearEventoBody no incluye estado: todo evento nace planificado. El máximo de
// los montos es el mayor entero que JavaScript guarda sin perder precisión.
type CrearEventoBody struct {
	Nombre       string `json:"nombre" minLength:"1" maxLength:"200" doc:"Nombre del evento." example:"Feria del Libro de Arte"`
	Lugar        string `json:"lugar" minLength:"1" maxLength:"200" doc:"Dónde se realiza." example:"Centro Cultural"`
	FechaInicio  string `json:"fecha_inicio" format:"date" doc:"Primer día del evento." example:"2027-03-10"`
	FechaFin     string `json:"fecha_fin" format:"date" doc:"Último día del evento. No puede ser anterior al inicio." example:"2027-03-12"`
	FondoInicial int64  `json:"fondo_inicial" minimum:"0" maximum:"9007199254740991" doc:"Efectivo con que parte la caja, en pesos." example:"50000"`
}

// ActualizarEventoBody usa punteros para distinguir un campo que no se envió.
type ActualizarEventoBody struct {
	Nombre       *string `json:"nombre,omitempty" minLength:"1" maxLength:"200" doc:"Nuevo nombre." example:"Feria del Libro de Arte"`
	Lugar        *string `json:"lugar,omitempty" minLength:"1" maxLength:"200" doc:"Nuevo lugar." example:"Centro Cultural"`
	FechaInicio  *string `json:"fecha_inicio,omitempty" format:"date" doc:"Nuevo primer día." example:"2027-03-10"`
	FechaFin     *string `json:"fecha_fin,omitempty" format:"date" doc:"Nuevo último día. No puede quedar antes del inicio." example:"2027-03-12"`
	FondoInicial *int64  `json:"fondo_inicial,omitempty" minimum:"0" maximum:"9007199254740991" doc:"Nuevo fondo inicial, en pesos." example:"50000"`
	Estado       *string `json:"estado,omitempty" enum:"en_curso" doc:"Solo permite pasar el evento a en_curso." example:"en_curso"`
}

// EventoRuta es el {id} que comparten las rutas de un evento.
type EventoRuta struct {
	ID string `path:"id" format:"uuid" minLength:"36" maxLength:"36" doc:"Identificador del evento."`
}

type CrearEventoInput struct {
	Body CrearEventoBody
}

type CrearEventoOutput struct {
	Location string `header:"Location" doc:"Ruta del evento creado."`
	Body     Evento
}

type ListarEventosInput struct {
	Estado string `query:"estado" enum:"planificado,en_curso,cerrado" doc:"Filtra por estado. Sin él, devuelve todos."`
}

type ListarEventosBody struct {
	Eventos []Evento `json:"eventos" nullable:"false" doc:"Eventos que cumplen el filtro, del más reciente al más antiguo."`
	Total   int      `json:"total" doc:"Cantidad de eventos que cumplen el filtro." example:"1"`
}

type ListarEventosOutput struct {
	Body ListarEventosBody
}

type ActualizarEventoInput struct {
	EventoRuta
	Body ActualizarEventoBody
}

type EventoOutput struct {
	Body Evento
}

func (m *manejadores) registrarEventos(contrato huma.API) {
	etiquetas := []string{"eventos"}
	huma.Register(contrato, conPermiso(permisoConsultar, huma.Operation{
		OperationID: "listar-eventos",
		Method:      http.MethodGet,
		Path:        "/api/eventos",
		Summary:     "Lista los eventos",
		Description: "Devuelve los eventos, del más reciente al más antiguo. Se puede filtrar por estado.",
		Tags:        etiquetas,
	}), m.listarEventos)
	huma.Register(contrato, conPermiso(permisoAdministrar, huma.Operation{
		OperationID:   "crear-evento",
		Method:        http.MethodPost,
		Path:          "/api/eventos",
		Summary:       "Crea un evento",
		Description:   "Crea un evento, que siempre nace planificado.",
		Tags:          etiquetas,
		DefaultStatus: http.StatusCreated,
	}), m.crearEvento)
	huma.Register(contrato, conPermiso(permisoConsultar, huma.Operation{
		OperationID: "obtener-evento",
		Method:      http.MethodGet,
		Path:        "/api/eventos/{id}",
		Summary:     "Obtiene un evento",
		Description: "Devuelve un evento por su identificador.",
		Tags:        etiquetas,
	}, http.StatusNotFound), m.obtenerEvento)
	huma.Register(contrato, conPermiso(permisoAdministrar, huma.Operation{
		OperationID: "actualizar-evento",
		Method:      http.MethodPatch,
		Path:        "/api/eventos/{id}",
		Summary:     "Edita un evento",
		Description: "Cambia solo los campos enviados. El estado solo puede pasar a en_curso. Un evento cerrado responde 422.",
		Tags:        etiquetas,
	}, http.StatusNotFound), m.actualizarEvento)
}

func (m *manejadores) listarEventos(ctx context.Context, entrada *ListarEventosInput) (*ListarEventosOutput, error) {
	eventos, err := m.servicio.ListarEventos(ctx, entrada.Estado)
	if err != nil {
		return nil, errorDeDominio(err)
	}
	lista := convertir(eventos, eventoDesdeDominio)
	return &ListarEventosOutput{Body: ListarEventosBody{Eventos: lista, Total: len(lista)}}, nil
}

func (m *manejadores) crearEvento(ctx context.Context, entrada *CrearEventoInput) (*CrearEventoOutput, error) {
	evento, err := m.servicio.CrearEvento(ctx, service.NuevoEvento{
		Nombre:       entrada.Body.Nombre,
		Lugar:        entrada.Body.Lugar,
		FechaInicio:  fecha(entrada.Body.FechaInicio),
		FechaFin:     fecha(entrada.Body.FechaFin),
		FondoInicial: entrada.Body.FondoInicial,
	})
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &CrearEventoOutput{Location: "/api/eventos/" + evento.ID, Body: eventoDesdeDominio(evento)}, nil
}

func (m *manejadores) obtenerEvento(ctx context.Context, entrada *EventoRuta) (*EventoOutput, error) {
	evento, err := m.servicio.ObtenerEvento(ctx, normalizarID(entrada.ID))
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &EventoOutput{Body: eventoDesdeDominio(evento)}, nil
}

func (m *manejadores) actualizarEvento(ctx context.Context, entrada *ActualizarEventoInput) (*EventoOutput, error) {
	evento, err := m.servicio.ActualizarEvento(ctx, normalizarID(entrada.ID), service.CambiosEvento{
		Nombre:       entrada.Body.Nombre,
		Lugar:        entrada.Body.Lugar,
		FechaInicio:  fechaOpcional(entrada.Body.FechaInicio),
		FechaFin:     fechaOpcional(entrada.Body.FechaFin),
		FondoInicial: entrada.Body.FondoInicial,
		Estado:       entrada.Body.Estado,
	})
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &EventoOutput{Body: eventoDesdeDominio(evento)}, nil
}

func eventoDesdeDominio(e store.Evento) Evento {
	return Evento{
		ID:            e.ID,
		Nombre:        e.Nombre,
		Lugar:         e.Lugar,
		FechaInicio:   e.FechaInicio.Format(time.DateOnly),
		FechaFin:      e.FechaFin.Format(time.DateOnly),
		FondoInicial:  e.FondoInicial,
		Estado:        e.Estado,
		CreadoEn:      e.CreadoEn,
		ActualizadoEn: e.ActualizadoEn,
	}
}
