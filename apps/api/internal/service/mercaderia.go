package service

import (
	"context"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

// ListarMercaderia devuelve la mercadería de un evento, también si está cerrado.
func (s *Eventos) ListarMercaderia(ctx context.Context, eventoID string) ([]store.Mercaderia, error) {
	return s.store.ListarMercaderia(ctx, eventoID)
}

// GuardarMercaderia deja la línea del producto con las cantidades dadas. Son
// totales, no sumas: repetir la misma petición da el mismo resultado.
func (s *Eventos) GuardarMercaderia(ctx context.Context, eventoID string, linea store.Mercaderia) error {
	return s.store.GuardarMercaderia(ctx, eventoID, linea, func(evento store.Evento) error {
		if err := exigirAbierto(evento); err != nil {
			return err
		}
		return revisar(
			regla{linea.Cargada >= 0, "cargada", "Las unidades cargadas no pueden ser negativas."},
			regla{linea.Devuelta >= 0, "devuelta", "Las unidades devueltas no pueden ser negativas."},
			regla{linea.Devuelta <= linea.Cargada, "devuelta", "No se puede devolver más de lo que se cargó."},
		)
	})
}
