package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

// Mercaderia es la línea de un producto en un evento.
type Mercaderia struct {
	ProductoID string `json:"producto_id" format:"uuid" doc:"Identificador del producto en el servicio de Productos." example:"9b2b6c1e-4f3a-4c1d-9a7e-2f5b8c3d1e4f"`
	Cargada    int64  `json:"cargada" doc:"Unidades que se llevaron al evento." example:"40"`
	Devuelta   int64  `json:"devuelta" doc:"Unidades que volvieron." example:"3"`
}

type GuardarMercaderiaBody struct {
	Cargada  int64 `json:"cargada" minimum:"0" maximum:"9007199254740991" doc:"Total de unidades que se llevaron al evento." example:"40"`
	Devuelta int64 `json:"devuelta" minimum:"0" maximum:"9007199254740991" doc:"Total de unidades que volvieron. No puede superar a las cargadas." example:"3"`
}

type GuardarMercaderiaInput struct {
	EventoRuta
	ProductoID string `path:"producto_id" format:"uuid" minLength:"36" maxLength:"36" doc:"Identificador del producto en el servicio de Productos."`
	Body       GuardarMercaderiaBody
}

type MercaderiaOutput struct {
	Body Mercaderia
}

type ListarMercaderiaBody struct {
	Mercaderia []Mercaderia `json:"mercaderia" nullable:"false" doc:"Una línea por producto."`
	Total      int          `json:"total" doc:"Cantidad de productos. No es la suma de las unidades." example:"1"`
}

type ListarMercaderiaOutput struct {
	Body ListarMercaderiaBody
}

func (m *manejadores) registrarMercaderia(contrato huma.API) {
	etiquetas := []string{"mercaderia"}
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{
		OperationID: "listar-mercaderia",
		Method:      http.MethodGet,
		Path:        "/api/eventos/{id}/mercaderia",
		Summary:     "Lista la mercadería de un evento",
		Description: "Devuelve las unidades cargadas y devueltas de cada producto.",
		Tags:        etiquetas,
	}, http.StatusNotFound), m.listarMercaderia)
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{
		OperationID: "guardar-mercaderia",
		Method:      http.MethodPut,
		Path:        "/api/eventos/{id}/mercaderia/{producto_id}",
		Summary:     "Guarda las unidades de un producto",
		Description: "Deja al producto con las cantidades enviadas, que son totales. Repetir la petición da el mismo resultado. No mueve el stock ni comprueba que el producto exista. Un evento cerrado responde 422.",
		Tags:        etiquetas,
	}, http.StatusNotFound), m.guardarMercaderia)
}

func (m *manejadores) listarMercaderia(ctx context.Context, entrada *EventoRuta) (*ListarMercaderiaOutput, error) {
	lineas, err := m.servicio.ListarMercaderia(ctx, normalizarID(entrada.ID))
	if err != nil {
		return nil, errorDeDominio(err)
	}
	lista := convertir(lineas, mercaderiaDesdeDominio)
	return &ListarMercaderiaOutput{Body: ListarMercaderiaBody{Mercaderia: lista, Total: len(lista)}}, nil
}

func (m *manejadores) guardarMercaderia(ctx context.Context, entrada *GuardarMercaderiaInput) (*MercaderiaOutput, error) {
	linea := store.Mercaderia{
		ProductoID: normalizarID(entrada.ProductoID),
		Cargada:    entrada.Body.Cargada,
		Devuelta:   entrada.Body.Devuelta,
	}
	if err := m.servicio.GuardarMercaderia(ctx, normalizarID(entrada.ID), linea); err != nil {
		return nil, errorDeDominio(err)
	}
	return &MercaderiaOutput{Body: mercaderiaDesdeDominio(linea)}, nil
}

func mercaderiaDesdeDominio(l store.Mercaderia) Mercaderia {
	return Mercaderia{ProductoID: l.ProductoID, Cargada: l.Cargada, Devuelta: l.Devuelta}
}
