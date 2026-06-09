package capacontroladores

import (
	capafachada "almacenamiento/capaFachada/fachada"
	"context"
	"fmt"
	"strconv"
	"strings"

	pb "example.com/serviciosAudio"
)

type ServidorMetadatos struct {
	pb.UnimplementedMetadatosServiceServer
	Fachada *capafachada.FachadaAlmacenamiento
}

// IniciarSesion implementa el login básico requerido por el .proto
func (s *ServidorMetadatos) IniciarSesion(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	if req.Nickname == "" {
		return &pb.LoginResponse{Exitoso: false, Mensaje: "Nickname requerido"}, nil
	}
	return &pb.LoginResponse{
		Exitoso:  true,
		Nickname: req.Nickname,
		Mensaje:  "Sesión iniciada correctamente en almacenamiento",
	}, nil
}

// ListarAudiosPorTipo mapea el catálogo polimórfico adaptándolo a lo que el streaming espera
func (s *ServidorMetadatos) ListarAudiosPorTipo(ctx context.Context, req *pb.TipoAudioRequest) (*pb.ListaAudiosResponse, error) {
	canciones, err := s.Fachada.ListarCanciones()
	if err != nil {
		return nil, err
	}

	var audios []*pb.AudioMetadata
	for _, c := range canciones {
		// CORRECCIÓN DE FILTRADO: El servidor de streaming puede pedir por el Genero (ej: "Reggaeton")
		// o por el Tipo de Audio (ej: "Musica"). Validamos ambos para que no retorne vacío.
		if req.Tipo == "" || strings.EqualFold(c.Genero, req.Tipo) || strings.EqualFold(c.TipoAudio, req.Tipo) || req.Tipo == "Todos" {

			// Creamos el objeto extendido tal cual lo define tu .proto
			metaOut := &pb.AudioMetadata{
				Id:       strconv.Itoa(c.Id),
				Titulo:   c.Titulo,
				Autor:    c.Artista,
				Duracion: c.Duracion,
				Tipo:     c.TipoAudio,
				Genero:   c.Genero,
			}

			// Inyectamos los metadatos específicos en los campos planos del .proto según el tipo
			if c.Metadatos != nil {
				switch c.TipoAudio {
				case "Musica":
					metaOut.Album = c.Metadatos["album"]
				case "Podcast":
					metaOut.NombreEpisodio = c.Metadatos["tituloEpisodio"]
					metaOut.NotasShow = c.Metadatos["nombrePodcast"]
				case "Audiolibro":
					metaOut.Narrador = c.Metadatos["narrador"]
					metaOut.Editorial = c.Metadatos["autor"]
				case "RuidoBlanco":
					metaOut.FuenteSonido = c.Metadatos["fuenteAudio"]
					metaOut.UsoSugerido = c.Metadatos["usoSugerido"]
				}
			}

			audios = append(audios, metaOut)
		}
	}

	return &pb.ListaAudiosResponse{Audios: audios}, nil
}

// BuscarAudio permite encontrar canciones por su título o incluso por su ID en formato texto
func (s *ServidorMetadatos) BuscarAudio(ctx context.Context, req *pb.BusquedaRequest) (*pb.AudioMetadata, error) {
	canciones, err := s.Fachada.ListarCanciones()
	if err != nil {
		return nil, err
	}

	for _, c := range canciones {
		// CORRECCIÓN CLAVE: Si el servidor de streaming busca por el título O si pasa el ID numérico en formato String
		if strings.EqualFold(c.Titulo, req.Nombre) || strconv.Itoa(c.Id) == req.Nombre {
			return &pb.AudioMetadata{
				Id:       strconv.Itoa(c.Id),
				Titulo:   c.Titulo,
				Autor:    c.Artista,
				Duracion: c.Duracion,
				Tipo:     c.TipoAudio,
				Genero:   c.Genero,
				Album:    c.Metadatos["album"],
			}, nil
		}
	}

	return nil, fmt.Errorf("no se encontró el audio con criterio de búsqueda: %s", req.Nombre)
}
