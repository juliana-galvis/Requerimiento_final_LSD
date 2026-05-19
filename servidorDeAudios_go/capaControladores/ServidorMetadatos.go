package capacontroladores

import (
	capaaccesodatos "almacenamiento/capaAccesoDatos"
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

func (s *ServidorMetadatos) ListarAudiosPorTipo(ctx context.Context, req *pb.TipoAudioRequest) (*pb.ListaAudiosResponse, error) {
	canciones, err := s.Fachada.ListarCanciones()
	if err != nil {
		return nil, err
	}

	var audios []*pb.AudioMetadata
	for _, c := range canciones {
		if strings.EqualFold(c.Genero, req.Tipo) {
			audios = append(audios, &pb.AudioMetadata{
				Id:       strconv.Itoa(c.Id),
				Titulo:   c.Titulo,
				Autor:    c.Artista,
				Duracion: c.Duracion,
				Tipo:     c.Genero,
			})
		}
	}

	return &pb.ListaAudiosResponse{Audios: audios}, nil
}

func (s *ServidorMetadatos) IniciarSesion(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	repoUsuarios := capaaccesodatos.GetRepositorioUsuarios()
	if repoUsuarios.ValidarCredenciales(req.Nickname, req.Contrasena) {
		return &pb.LoginResponse{
			Exitoso:  true,
			Nickname: req.Nickname,
			Mensaje:  "Login correcto",
		}, nil
	}
	return &pb.LoginResponse{
		Exitoso: false,
		Mensaje: "Credenciales inválidas",
	}, nil
}

func (s *ServidorMetadatos) BuscarAudio(ctx context.Context, req *pb.BusquedaRequest) (*pb.AudioMetadata, error) {
	canciones, err := s.Fachada.ListarCanciones()
	if err != nil {
		return nil, err
	}

	for _, c := range canciones {
		if strings.EqualFold(c.Titulo, req.Nombre) {
			return &pb.AudioMetadata{
				Id:       strconv.Itoa(c.Id),
				Titulo:   c.Titulo,
				Autor:    c.Artista,
				Duracion: c.Duracion,
				Tipo:     c.Genero,
			}, nil
		}
	}

	return nil, fmt.Errorf("no se encontró el audio con nombre %s", req.Nombre)
}
