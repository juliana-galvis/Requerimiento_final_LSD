package capafachada

import (
	capaaccesodatos "almacenamiento/capaAccesoDatos"
	dtos "almacenamiento/capaFachada/DTOs"
	componentconexioncola "almacenamiento/componentConexionCola"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FachadaAlmacenamiento struct {
	repo         *capaaccesodatos.RepositorioCanciones
	conexionCola *componentconexioncola.RabbitPublisher
}

func NuevaFachadaAlmacenamiento() *FachadaAlmacenamiento {
	fmt.Println("Inicializando fachada de almacenamiento...")

	repo := capaaccesodatos.GetRepositorioCanciones()

	files, err := filepath.Glob("recursos/**/*.mp3")
	if err == nil {
		for _, f := range files {
			data, _ := os.ReadFile(f)
			titulo := strings.TrimSuffix(filepath.Base(f), ".mp3")

			genero := "Musica"
			if strings.Contains(strings.ToLower(f), "podcast") {
				genero = "Podcast"
			} else if strings.Contains(strings.ToLower(f), "audiolibro") {
				genero = "Audiolibro"
			} else if strings.Contains(strings.ToLower(f), "ruido") {
				genero = "Ruido Blanco"
			}

			repo.GuardarCancion(titulo, genero, "Desconocido", data)
		}
		fmt.Printf("Se inicializaron %d audios desde recursos\n", len(files))
	}

	conexionCola, err := componentconexioncola.NewRabbitPublisher()
	if err != nil {
		fmt.Println("Error al conectar con RabbitMQ:", err)
		conexionCola = nil
	}

	return &FachadaAlmacenamiento{
		repo:         repo,
		conexionCola: conexionCola,
	}
}

func (thisF *FachadaAlmacenamiento) GuardarCancion(objCancion dtos.CancionAlmacenarDTOInput, data []byte) (dtos.CancionAlmacenadaDTORespuesta, error) {
	cancion, err := thisF.repo.GuardarCancion(objCancion.Titulo, objCancion.Genero, objCancion.Artista, data)
	if err != nil {
		return dtos.CancionAlmacenadaDTORespuesta{}, err
	}

	if thisF.conexionCola != nil {
		thisF.conexionCola.PublicarNotificacion(componentconexioncola.NotificacionCancion{
			Id:        fmt.Sprintf("%d", cancion.Id),
			Titulo:    objCancion.Titulo,
			Artista:   objCancion.Artista,
			Genero:    objCancion.Genero,
			FechaHora: time.Now().Format("2006-01-02 15:04:05"),
			Frase:     "¡La música alegra el alma!",
			Mensaje:   "Nueva canción almacenada: " + objCancion.Titulo,
		})
	}

	return dtos.CancionAlmacenadaDTORespuesta{
		Id:       cancion.Id,
		Titulo:   cancion.Titulo,
		Artista:  cancion.Artista,
		Genero:   cancion.Genero,
		Ruta:     cancion.Ruta,
		Duracion: cancion.Duracion,
	}, nil
}

func (thisF *FachadaAlmacenamiento) ListarCanciones() ([]dtos.CancionAlmacenadaDTORespuesta, error) {
	canciones, err := thisF.repo.ListarCanciones()
	if err != nil {
		return nil, err
	}

	var lista []dtos.CancionAlmacenadaDTORespuesta
	for _, c := range canciones {
		lista = append(lista, dtos.CancionAlmacenadaDTORespuesta{
			Id:       c.Id,
			Titulo:   c.Titulo,
			Artista:  c.Artista,
			Genero:   c.Genero,
			Ruta:     c.Ruta,
			Duracion: c.Duracion,
		})
	}
	return lista, nil
}

func (thisF *FachadaAlmacenamiento) ListarGeneros() []string {
	return thisF.repo.ListarGeneros()
}

func (f *FachadaAlmacenamiento) GetRepo() *capaaccesodatos.RepositorioCanciones {
	return f.repo
}
