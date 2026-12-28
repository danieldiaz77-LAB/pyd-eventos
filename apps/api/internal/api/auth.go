package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Algoritmos de firma aceptados para el JWT del servicio de identidad (DAS §6).
var algoritmosPermitidos = []string{"EdDSA", "RS256"}

// rutasPublicas no exigen sesión: la salud la consultan Compose y los
// orquestadores sin credenciales (DAS §8).
var rutasPublicas = map[string]bool{"/healthz": true, "/readyz": true}

// reclamos es lo que se lee del JWT de Identidad: los estándar y la lista de
// permisos del usuario.
type reclamos struct {
	Permisos []string `json:"permisos"`
	jwt.RegisteredClaims
}

// acceso es lo que Proteger averiguó de la petición. autorizar lo lee del
// contexto para decidir si la operación se permite.
type acceso struct {
	sinAutenticacion bool
	permisos         []string
}

type claveAcceso struct{}

func conAcceso(r *http.Request, a acceso) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), claveAcceso{}, a))
}

// Proteger exige un JWT válido en todas las rutas salvo las de salud y deja sus
// permisos en el contexto. Sin jwksURL (solo dev/test, lo valida config.Cargar)
// no exige sesión y lo deja marcado, para que autorizar también deje pasar.
// El JWKS se refresca en segundo plano hasta que ctx termina.
func Proteger(ctx context.Context, jwksURL string, siguiente http.Handler) (http.Handler, error) {
	if strings.TrimSpace(jwksURL) == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			siguiente.ServeHTTP(w, conAcceso(r, acceso{sinAutenticacion: true}))
		}), nil
	}
	llaves, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, err
	}
	return conAutenticacion(llaves.Keyfunc, siguiente), nil
}

func conAutenticacion(llaves jwt.Keyfunc, siguiente http.Handler) http.Handler {
	analizador := jwt.NewParser(jwt.WithValidMethods(algoritmosPermitidos), jwt.WithExpirationRequired())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rutasPublicas[r.URL.Path] {
			siguiente.ServeHTTP(w, r)
			return
		}
		token := tokenDeSolicitud(r)
		if token == "" {
			escribirProblem(w, http.StatusUnauthorized, "no autenticado", "falta el token de sesión")
			return
		}
		var datos reclamos
		if _, err := analizador.ParseWithClaims(token, &datos, llaves); err != nil {
			escribirProblem(w, http.StatusUnauthorized, "token inválido", "no se pudo validar el token")
			return
		}
		siguiente.ServeHTTP(w, conAcceso(r, acceso{permisos: datos.Permisos}))
	})
}

func tokenDeSolicitud(r *http.Request) string {
	if cookie, err := r.Cookie("sesion"); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	autorizacion := r.Header.Get("Authorization")
	if len(autorizacion) > len("bearer ") && strings.EqualFold(autorizacion[:len("bearer ")], "bearer ") {
		return strings.TrimSpace(autorizacion[len("bearer "):])
	}
	return ""
}
