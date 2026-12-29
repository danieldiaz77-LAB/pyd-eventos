package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/service"
	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

// Gasto es la respuesta de las operaciones de gastos.
type Gasto struct {
	ID           string    `json:"id" format:"uuid" doc:"Identificador del gasto." example:"7c9e6679-7425-40de-944b-e07fc1f90ae7"`
	Tipo         string    `json:"tipo" enum:"stand,patente,arriendo,transporte,estacionamiento,colacion,otro" doc:"Tipo de gasto." example:"transporte"`
	Concepto     string    `json:"concepto" doc:"En qué se gastó." example:"Flete de ida"`
	Monto        int64     `json:"monto" doc:"Monto en pesos." example:"25000"`
	PagadoDeCaja bool      `json:"pagado_de_caja" doc:"Si se pagó con el efectivo de la caja del evento." example:"true"`
	CreadoEn     time.Time `json:"creado_en" doc:"Cuándo se registró."`
}

type CrearGastoBody struct {
	Tipo         string `json:"tipo" enum:"stand,patente,arriendo,transporte,estacionamiento,colacion,otro" doc:"Tipo de gasto." example:"transporte"`
	Concepto     string `json:"concepto" minLength:"1" maxLength:"200" doc:"En qué se gastó." example:"Flete de ida"`
	Monto        int64  `json:"monto" minimum:"1" maximum:"9007199254740991" doc:"Monto en pesos, mayor que cero." example:"25000"`
	PagadoDeCaja bool   `json:"pagado_de_caja" doc:"Si se pagó con el efectivo de la caja del evento." example:"true"`
}

type CrearGastoInput struct {
	EventoRuta
	Body CrearGastoBody
}

type GastoOutput struct {
	Body Gasto
}

type ListarGastosBody struct {
	Gastos []Gasto `json:"gastos" nullable:"false" doc:"Gastos del evento, en el orden en que se registraron."`
	Total  int     `json:"total" doc:"Cantidad de gastos. No es la suma de los montos." example:"1"`
}

type ListarGastosOutput struct {
	Body ListarGastosBody
}

type EliminarGastoInput struct {
	EventoRuta
	GastoID string `path:"gasto_id" format:"uuid" minLength:"36" maxLength:"36" doc:"Identificador del gasto."`
}

func (m *manejadores) registrarGastos(contrato huma.API) {
	etiquetas := []string{"gastos"}
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{
		OperationID: "listar-gastos",
		Method:      http.MethodGet,
		Path:        "/api/eventos/{id}/gastos",
		Summary:     "Lista los gastos de un evento",
		Description: "Devuelve los gastos del evento en el orden en que se registraron.",
		Tags:        etiquetas,
	}, http.StatusNotFound), m.listarGastos)
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{
		OperationID:   "crear-gasto",
		Method:        http.MethodPost,
		Path:          "/api/eventos/{id}/gastos",
		Summary:       "Registra un gasto",
		Description:   "Agrega un gasto al evento. Un evento cerrado responde 422.",
		Tags:          etiquetas,
		DefaultStatus: http.StatusCreated,
	}, http.StatusNotFound), m.crearGasto)
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{
		OperationID:   "eliminar-gasto",
		Method:        http.MethodDelete,
		Path:          "/api/eventos/{id}/gastos/{gasto_id}",
		Summary:       "Elimina un gasto",
		Description:   "Borra un gasto del evento. Si ya no existe responde 404. Un evento cerrado responde 422.",
		Tags:          etiquetas,
		DefaultStatus: http.StatusNoContent,
	}, http.StatusNotFound), m.eliminarGasto)
}

func (m *manejadores) listarGastos(ctx context.Context, entrada *EventoRuta) (*ListarGastosOutput, error) {
	gastos, err := m.servicio.ListarGastos(ctx, normalizarID(entrada.ID))
	if err != nil {
		return nil, errorDeDominio(err)
	}
	lista := convertir(gastos, gastoDesdeDominio)
	return &ListarGastosOutput{Body: ListarGastosBody{Gastos: lista, Total: len(lista)}}, nil
}

func (m *manejadores) crearGasto(ctx context.Context, entrada *CrearGastoInput) (*GastoOutput, error) {
	gasto, err := m.servicio.CrearGasto(ctx, normalizarID(entrada.ID), service.NuevoGasto{
		Tipo:         entrada.Body.Tipo,
		Concepto:     entrada.Body.Concepto,
		Monto:        entrada.Body.Monto,
		PagadoDeCaja: entrada.Body.PagadoDeCaja,
	})
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &GastoOutput{Body: gastoDesdeDominio(gasto)}, nil
}

func (m *manejadores) eliminarGasto(ctx context.Context, entrada *EliminarGastoInput) (*struct{}, error) {
	if err := m.servicio.EliminarGasto(ctx, normalizarID(entrada.ID), normalizarID(entrada.GastoID)); err != nil {
		return nil, errorDeDominio(err)
	}
	return nil, nil
}

func gastoDesdeDominio(g store.Gasto) Gasto {
	return Gasto{
		ID:           g.ID,
		Tipo:         g.Tipo,
		Concepto:     g.Concepto,
		Monto:        g.Monto,
		PagadoDeCaja: g.PagadoDeCaja,
		CreadoEn:     g.CreadoEn,
	}
}
