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

			tipoAudio := "Musica"
			metadatos := make(map[string]string)

			if strings.Contains(strings.ToLower(f), "podcast") {
				tipoAudio = "Podcast"
				metadatos["nombrePodcast"] = "Podcast Inicial"
				metadatos["tituloEpisodio"] = titulo
				metadatos["host"] = "Desconocido"
			} else if strings.Contains(strings.ToLower(f), "audiolibro") {
				tipoAudio = "Audiolibro"
				metadatos["tituloLibro"] = titulo
				metadatos["autor"] = "Desconocido"
				metadatos["narrador"] = "Desconocido"
			} else if strings.Contains(strings.ToLower(f), "ruido") {
				tipoAudio = "RuidoBlanco"
				metadatos["tipoSound"] = "Ruido Blanco"
				metadatos["fuenteAudio"] = "Sintético"
				metadatos["usoSugerido"] = "Concentración"
			} else {
				metadatos["artistaPrincipal"] = "Desconocido"
				metadatos["album"] = "Sencillo"
				metadatos["generoMusical"] = "General"
			}

			repo.GuardarCancion(titulo, tipoAudio, metadatos, data)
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
	cancion, err := thisF.repo.GuardarCancion(objCancion.Titulo, objCancion.TipoAudio, objCancion.Metadatos, data)
	if err != nil {
		return dtos.CancionAlmacenadaDTORespuesta{}, err
	}

	if thisF.conexionCola != nil {
		thisF.conexionCola.PublicarNotificacion(componentconexioncola.NotificacionCancion{
			Id:        fmt.Sprintf("%d", cancion.Id),
			Titulo:    cancion.Titulo,
			Artista:   cancion.Artista,
			Genero:    cancion.Genero,
			FechaHora: time.Now().Format("2006-01-02 15:04:05"),
			Frase:     "¡Un nuevo audio polimórfico ha llegado!",
			Mensaje:   "Nuevo audio registrado [" + cancion.TipoAudio + "]: " + cancion.Titulo,
		})
	}

	return dtos.CancionAlmacenadaDTORespuesta{
		Id:        cancion.Id,
		Titulo:    cancion.Titulo,
		Artista:   cancion.Artista,
		Genero:    cancion.Genero,
		Ruta:      cancion.Ruta, // Mantiene la consistencia del path
		Duracion:  cancion.Duracion,
		TipoAudio: cancion.TipoAudio,
		Metadatos: cancion.Metadatos,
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
			Id:        c.Id,
			Titulo:    c.Titulo,
			Artista:   c.Artista,
			Genero:    c.Genero,
			Ruta:      c.Ruta,
			Duracion:  c.Duracion,
			TipoAudio: c.TipoAudio,
			Metadatos: c.Metadatos,
		})
	}
	return lista, nil
}

func (thisF *FachadaAlmacenamiento) BuscarCancionPorId(id int) (dtos.CancionAlmacenadaDTORespuesta, error) {
	canciones, err := thisF.repo.ListarCanciones()
	if err != nil {
		return dtos.CancionAlmacenadaDTORespuesta{}, err
	}

	for _, c := range canciones {
		if c.Id == id {
			return dtos.CancionAlmacenadaDTORespuesta{
				Id:        c.Id,
				Titulo:    c.Titulo,
				Artista:   c.Artista,
				Genero:    c.Genero,
				Ruta:      c.Ruta,
				Duracion:  c.Duracion,
				TipoAudio: c.TipoAudio,
				Metadatos: c.Metadatos,
			}, nil
		}
	}
	return dtos.CancionAlmacenadaDTORespuesta{}, fmt.Errorf("canción no encontrada en la fachada")
}

func (thisF *FachadaAlmacenamiento) ListarGeneros() []string {
	return thisF.repo.ListarGeneros()
}

func (f *FachadaAlmacenamiento) GetRepo() *capaaccesodatos.RepositorioCanciones {
	return f.repo
}
