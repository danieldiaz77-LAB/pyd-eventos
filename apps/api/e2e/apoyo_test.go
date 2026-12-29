//go:build e2e

package e2e

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// actualizar reescribe los golden con las respuestas de esta corrida. Hay que
// revisar el diff antes de dejarlo en un commit.
var actualizar = flag.Bool("actualizar", false, "reescribe los golden de eventos")

const (
	consultarEventos   = "eventos:consultar"
	operarEventos      = "eventos:operar"
	administrarEventos = "eventos:administrar"

	// idInexistente es un UUID bien escrito que no corresponde a nada.
	idInexistente = "00000000-0000-4000-8000-000000000000"
)

type datosEvento struct {
	ID           string `json:"id"`
	Nombre       string `json:"nombre"`
	Lugar        string `json:"lugar"`
	FechaInicio  string `json:"fecha_inicio"`
	FechaFin     string `json:"fecha_fin"`
	FondoInicial int64  `json:"fondo_inicial"`
	Estado       string `json:"estado"`
}

func (e datosEvento) String() string {
	return fmt.Sprintf("%s · %s · %s a %s · fondo %d · %s", e.Nombre, e.Lugar, e.FechaInicio, e.FechaFin, e.FondoInicial, e.Estado)
}

type listaEventos struct {
	Eventos []datosEvento `json:"eventos"`
	Total   int           `json:"total"`
}

// respuestaAPI es lo que se comprueba de cada respuesta. Campos trae la
// ubicación de cada error (errors[].location).
type respuestaAPI struct {
	Estado    int
	Campos    []string
	Location  string
	Contenido string
}

func (r respuestaAPI) String() string {
	if len(r.Campos) == 0 {
		return fmt.Sprint(r.Estado)
	}
	return fmt.Sprintf("%d en %s", r.Estado, strings.Join(r.Campos, ", "))
}

// clienteAPI habla HTTP con el binario real usando un token.
type clienteAPI struct {
	t     *testing.T
	token string
}

// levantarAPI inicia el binario real con autenticación y devuelve una función
// que crea clientes con los permisos dados.
func levantarAPI(t *testing.T, ambiente string, extra ...string) func(permisos ...string) clienteAPI {
	t.Helper()
	jwks, firmar := servidorJWKS(t)
	t.Cleanup(iniciar(t, ambiente, baseDePrueba(t), append(extra, "AUTH_JWKS_URL="+jwks)...))
	return func(permisos ...string) clienteAPI {
		return clienteAPI{t: t, token: firmar(time.Hour, permisos...)}
	}
}

// pedir envía la petición y deja el JSON de una respuesta exitosa en salida. El
// cuerpo puede ser un texto JSON tal cual o un valor. No corta la prueba, para
// poder usarlo desde varias goroutines.
func (c clienteAPI) pedir(metodo, ruta string, cuerpo, salida any) respuestaAPI {
	c.t.Helper()
	var lector io.Reader
	if texto, esTexto := cuerpo.(string); esTexto {
		lector = strings.NewReader(texto)
	} else if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			c.t.Error(err)
		}
		lector = strings.NewReader(string(datos))
	}
	peticion, err := http.NewRequest(metodo, "http://127.0.0.1:8080"+ruta, lector)
	if err != nil {
		c.t.Error(err)
		return respuestaAPI{}
	}
	peticion.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		peticion.Header.Set("Authorization", "Bearer "+c.token)
	}
	cliente := http.Client{Timeout: 7 * time.Second}
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		c.t.Error(err)
		return respuestaAPI{}
	}
	defer respuesta.Body.Close()
	contenido, err := io.ReadAll(respuesta.Body)
	if err != nil {
		c.t.Error(err)
	}
	r := respuestaAPI{Estado: respuesta.StatusCode, Location: respuesta.Header.Get("Location"), Contenido: string(contenido)}
	if r.Estado < 400 {
		if salida != nil {
			if err := json.Unmarshal(contenido, salida); err != nil {
				c.t.Errorf("%s %s: %v: %s", metodo, ruta, err, contenido)
			}
		}
		return r
	}
	var problema struct {
		Status int `json:"status"`
		Errors []struct {
			Location string `json:"location"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(contenido, &problema); err != nil || problema.Status != r.Estado || respuesta.Header.Get("Content-Type") != "application/problem+json" {
		c.t.Errorf("%s %s: error fuera de RFC 9457: %s", metodo, ruta, contenido)
	}
	for _, e := range problema.Errors {
		r.Campos = append(r.Campos, e.Location)
	}
	return r
}

// exigir pide y corta la prueba si el código no es el esperado.
func (c clienteAPI) exigir(esperado int, metodo, ruta string, cuerpo, salida any) respuestaAPI {
	c.t.Helper()
	r := c.pedir(metodo, ruta, cuerpo, salida)
	if r.Estado != esperado {
		c.t.Fatalf("%s %s: esperado %d, recibido %d: %s", metodo, ruta, esperado, r.Estado, r.Contenido)
	}
	return r
}

// rechazo es una petición que debe fallar, con la ubicación del error.
type rechazo struct {
	nombre, metodo, ruta string
	cuerpo               any
	estado               int
	campo                string
}

// comprobarRechazos envía cada petición y anota la respuesta real en el informe.
func (c clienteAPI) comprobarRechazos(i *informe, casos []rechazo) {
	c.t.Helper()
	for _, caso := range casos {
		r := c.pedir(caso.metodo, caso.ruta, caso.cuerpo, nil)
		if r.Estado != caso.estado || strings.Join(r.Campos, ", ") != caso.campo {
			c.t.Errorf("%s: esperado %d en %q, recibido %s: %s", caso.nombre, caso.estado, caso.campo, r, r.Contenido)
		}
		i.linea("%s: %s", caso.nombre, r)
	}
}

// informe junta un reporte sin ids ni fechas de creación, igual en cada corrida.
type informe struct{ strings.Builder }

func nuevoInforme(titulo string) *informe {
	i := &informe{}
	fmt.Fprintf(i, "# %s\n", titulo)
	return i
}

func (i *informe) seccion(titulo string) { fmt.Fprintf(i, "\n## %s\n\n", titulo) }

func (i *informe) linea(formato string, valores ...any) {
	fmt.Fprintf(i, "- "+formato+"\n", valores...)
}

func (i *informe) comparar(t *testing.T, archivo string) {
	t.Helper()
	ruta := filepath.Join("testdata", archivo)
	if *actualizar {
		if err := os.WriteFile(ruta, []byte(i.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	golden, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if i.String() != string(golden) {
		t.Fatalf("golden distinto a %s:\n%s", ruta, i)
	}
}
