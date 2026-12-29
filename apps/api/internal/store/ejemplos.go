package store

import "time"

// NuevaMemoriaConEjemplos crea un almacén con tres eventos ficticios, uno por
// estado, para probar la API en desarrollo. El cerrado permite ver sus rechazos
// mientras no exista la operación de cierre.
func NuevaMemoriaConEjemplos() *Memoria {
	dia := func(mes time.Month, numero int) time.Time {
		return time.Date(2027, mes, numero, 0, 0, 0, 0, time.UTC)
	}
	creado := dia(time.January, 4)
	juego, libro := "c0000000-0000-4000-8000-000000000001", "c0000000-0000-4000-8000-000000000002"
	registros := []*registro{
		{
			evento: Evento{
				ID: "e0000000-0000-4000-8000-000000000001", Nombre: "Feria de ejemplo planificada", Lugar: "Plaza Ficticia",
				FechaInicio: dia(time.May, 7), FechaFin: dia(time.May, 9), FondoInicial: 60000, Estado: EstadoPlanificado,
			},
			gastos: []Gasto{
				{ID: "a0000000-0000-4000-8000-000000000001", Tipo: "patente", Concepto: "Permiso de ejemplo", Monto: 18000, CreadoEn: creado},
			},
			mercaderia: map[string]Mercaderia{},
		},
		{
			evento: Evento{
				ID: "e0000000-0000-4000-8000-000000000002", Nombre: "Feria de ejemplo en curso", Lugar: "Centro Inventado",
				FechaInicio: dia(time.March, 10), FechaFin: dia(time.March, 14), FondoInicial: 50000, Estado: EstadoEnCurso,
			},
			gastos: []Gasto{
				{ID: "a0000000-0000-4000-8000-000000000002", Tipo: "stand", Concepto: "Stand de ejemplo", Monto: 120000, CreadoEn: creado},
				{ID: "a0000000-0000-4000-8000-000000000003", Tipo: "colacion", Concepto: "Almuerzo de ejemplo", Monto: 9000, PagadoDeCaja: true, CreadoEn: creado},
			},
			mercaderia: map[string]Mercaderia{
				juego: {ProductoID: juego, Cargada: 40},
				libro: {ProductoID: libro, Cargada: 12},
			},
		},
		{
			evento: Evento{
				ID: "e0000000-0000-4000-8000-000000000003", Nombre: "Feria de ejemplo cerrada", Lugar: "Parque Imaginario",
				FechaInicio: dia(time.January, 15), FechaFin: dia(time.January, 17), FondoInicial: 40000, Estado: EstadoCerrado,
			},
			gastos: []Gasto{
				{ID: "a0000000-0000-4000-8000-000000000004", Tipo: "transporte", Concepto: "Flete de ejemplo", Monto: 25000, PagadoDeCaja: true, CreadoEn: creado},
			},
			mercaderia: map[string]Mercaderia{
				juego: {ProductoID: juego, Cargada: 40, Devuelta: 3},
			},
		},
	}
	m := NuevaMemoria()
	for _, r := range registros {
		r.evento.CreadoEn, r.evento.ActualizadoEn = creado, creado
		m.eventos[r.evento.ID] = r
	}
	return m
}
