package capaaccesodatos

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	pb "example.com/serviciosAudio"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Cancion struct {
	Id      string
	Titulo  string
	Artista string
	Genero  string
	Ruta    string
}

type RepositorioCanciones struct {
	mu             sync.RWMutex
	cache          map[string]Cancion
	clienteGRPC    pb.MetadatosServiceClient
	connGRPC       *grpc.ClientConn
	servidorAudios string
}

func NuevoRepositorioCanciones(servidorAudios string) *RepositorioCanciones {
	repo := &RepositorioCanciones{
		cache:          make(map[string]Cancion),
		servidorAudios: servidorAudios,
	}

	if err := repo.conectarGRPC(); err != nil {
		log.Printf("⚠️  No se pudo conectar al servidor de audios en %s: %v", servidorAudios, err)
		log.Println("   El servidor de streaming funcionará pero no podrá reproducir hasta que el servidor de audios esté disponible.")
	} else {
		log.Printf("✅ Conectado al servidor de audios (gRPC) en %s", servidorAudios)
	}

	return repo
}

func (r *RepositorioCanciones) conectarGRPC() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(
		ctx,
		r.servidorAudios,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return fmt.Errorf("error al conectar gRPC: %w", err)
	}

	r.connGRPC = conn
	r.clienteGRPC = pb.NewMetadatosServiceClient(conn)
	return nil
}

func (r *RepositorioCanciones) GetCancionPorId(id string) (Cancion, error) {
	r.mu.RLock()
	if c, ok := r.cache[id]; ok {
		r.mu.RUnlock()
		return c, nil
	}
	r.mu.RUnlock()

	if r.clienteGRPC == nil {
		if err := r.conectarGRPC(); err != nil {
			return Cancion{}, fmt.Errorf("no hay conexión con el servidor de audios y no se puede reconectar: %w", err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tiposAudio := []string{"Musica", "Podcast", "Audiolibro", "Ruido Blanco", "RuidoBlanco"}

	for _, tipo := range tiposAudio {
		resp, err := r.clienteGRPC.ListarAudiosPorTipo(ctx, &pb.TipoAudioRequest{Tipo: tipo})
		if err != nil {
			continue
		}
		for _, audio := range resp.Audios {
			if audio.Id == id {
				cancion := Cancion{
					Id:      audio.Id,
					Titulo:  audio.Titulo,
					Artista: audio.Autor,
					Genero:  audio.Tipo,
					Ruta:    construirRutaArchivo(audio.Titulo, audio.Tipo, audio.Autor),
				}
				// Guardar en caché
				r.mu.Lock()
				r.cache[id] = cancion
				r.mu.Unlock()
				return cancion, nil
			}
		}
	}

	return Cancion{}, fmt.Errorf("no se encontró canción con ID %s en el servidor de audios", id)
}

func construirRutaArchivo(titulo, genero, artista string) string {
	return fmt.Sprintf("../servidorDeAudios_go/audios/%s_%s_%s.mp3", titulo, genero, artista)
}

func (r *RepositorioCanciones) Cerrar() {
	if r.connGRPC != nil {
		r.connGRPC.Close()
	}
}
