import type { HttpHandler } from 'msw'

// Mocks MSW de los endpoints que aún no existen. Se agregan junto con cada
// microcomponente de eventos.
export const handlers: HttpHandler[] = []
