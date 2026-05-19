package capaFachada

import (
	"fmt"
	"io"
	"log"
	"os"

	capaaccesodatos "servidorDeStreaming/capaAccesoDatos"
	componenteRMI "servidorDeStreaming/componenteRMI"

	pb "example.com/serviciosAudio"
)

type FachadaStreaming struct {
	Repo            *capaaccesodatos.RepositorioCanciones
	ClienteCallback *componenteRMI.ClienteCallbackAdmin
}

func NuevaFachadaStreaming(repo *capaaccesodatos.RepositorioCanciones, clienteCallback *componenteRMI.ClienteCallbackAdmin) *FachadaStreaming {
	return &FachadaStreaming{
		Repo:            repo,
		ClienteCallback: clienteCallback,
	}
}

func (f *FachadaStreaming) EnviarFragmentosAudio(idAudio string, stream pb.StreamingService_DescargarAudioServer) error {
	log.Printf("🎵 Iniciando streaming para audio ID=%s", idAudio)

	cancion, err := f.Repo.GetCancionPorId(idAudio)
	if err != nil {
		return fmt.Errorf("no se encontró la canción con ID %s: %w", idAudio, err)
	}

	log.Printf("   Título: %s | Artista: %s | Ruta: %s", cancion.Titulo, cancion.Artista, cancion.Ruta)
	file, err := os.Open(cancion.Ruta)
	if err != nil {
		rutaAlternativa := fmt.Sprintf("audios/%s_%s_%s.mp3", cancion.Titulo, cancion.Genero, cancion.Artista)
		file, err = os.Open(rutaAlternativa)
		if err != nil {
			return fmt.Errorf("no se pudo abrir el archivo de audio '%s': %w (también se intentó '%s')",
				cancion.Ruta, err, rutaAlternativa)
		}
		log.Printf("   Archivo abierto desde ruta alternativa: %s", rutaAlternativa)
	}
	defer file.Close()

	f.ClienteCallback.NotificarReproduccion(
		fmt.Sprintf("%s", cancion.Id), // convertir a string
		cancion.Titulo,
		cancion.Artista,
		cancion.Genero,
	)

	buf := make([]byte, 32*1024)
	chunkNum := 0

	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			log.Printf("✅ Streaming completo: %d chunks enviados para '%s'", chunkNum, cancion.Titulo)
			break
		}
		if err != nil {
			return fmt.Errorf("error leyendo el archivo de audio: %w", err)
		}

		if n > 0 {
			chunkNum++
			if err := stream.Send(&pb.AudioChunk{Data: buf[:n]}); err != nil {
				return fmt.Errorf("error enviando chunk #%d al cliente: %w", chunkNum, err)
			}
		}
	}

	return nil
}
