package utilidades

import (
	"fmt"
	"io"
	"log"
	"time"

	pb "example.com/serviciosAudio"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
)

func DecodificarReproducir(reader io.Reader, canalSincronizacion chan struct{}) {
	streamer, format, err := mp3.Decode(io.NopCloser(reader))
	if err != nil {
		log.Printf("Error decodificando MP3: %v", err)
		return
	}
	defer streamer.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/2))

	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		close(canalSincronizacion)
	})))
	<-canalSincronizacion
}

func RecibirAudio(
	stream pb.StreamingService_DescargarAudioClient,
	writer *io.PipeWriter,
	canalSincronizacion chan struct{}) {

	noFragmento := 0
	for {
		fragmento, err := stream.Recv()
		if err == io.EOF {
			fmt.Println("\n[INFO] Datos de audio recibidos totalmente.")
			writer.Close()
			break
		}
		if err != nil {
			log.Printf("\n[ERROR] Error recibiendo fragmento: %v", err)
			writer.Close()
			return
		}

		noFragmento++
		//Eco
		fmt.Printf("\r> Fragmento #%d recibido (%d bytes)... ", noFragmento, len(fragmento.Data))

		if _, err := writer.Write(fragmento.Data); err != nil {
			writer.Close()
			return
		}
	}
	<-canalSincronizacion
	fmt.Println("\nReproducción finalizada. Volviendo al menú...")
}
