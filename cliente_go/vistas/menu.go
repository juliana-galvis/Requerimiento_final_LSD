package vistas

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	util "cliente/utilidades"

	pb "example.com/serviciosAudio"
)

func MostrarMenuLogin(cMetadatos pb.MetadatosServiceClient, cStreaming pb.StreamingServiceClient, ctx context.Context) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n======= Spotify Unicauca =======")
		fmt.Println("1. Iniciar sesión")
		fmt.Println("2. Salir")
		fmt.Print("Seleccione una opción: ")

		opcion := leerLinea(reader)

		switch opcion {
		case "1":
			fmt.Print("Nickname: ")
			nick := leerLinea(reader)
			fmt.Print("Contraseña: ")
			pass := leerLinea(reader)

			resp, err := cMetadatos.IniciarSesion(ctx, &pb.LoginRequest{
				Nickname:   nick,
				Contrasena: pass,
			})
			if err != nil {
				fmt.Printf("[ERROR] Fallo al comunicarse con el servidor: %v\n", err)
				continue
			}

			if resp.Exitoso {
				fmt.Printf("\n✅ Bienvenido %s\n", resp.Nickname)
				MostrarMenuPrincipal(cMetadatos, cStreaming, ctx, reader)
			} else {
				fmt.Printf("\n❌ %s\n", resp.Mensaje)
			}

		case "2":
			fmt.Println("\nSaliendo de Spotify Unicauca... ¡Hasta pronto!")
			return

		default:
			fmt.Println("[!] Opción no válida.")
		}
	}
}

func MostrarMenuPrincipal(cMetadatos pb.MetadatosServiceClient, cStreaming pb.StreamingServiceClient, ctx context.Context, reader *bufio.Reader) {
	for {
		fmt.Println("\n======= Spotify Unicauca =======")
		fmt.Println("1. Ver tipos de audio")
		fmt.Println("2. Salir")
		fmt.Print("Seleccione una opción: ")

		opcion, _ := reader.ReadString('\n')
		opcion = strings.TrimSpace(opcion)

		if opcion == "2" {
			fmt.Println("\nSaliendo de Spotify Unicauca... ¡Hasta pronto!")
			break
		}
		if opcion == "1" {
			menuTipos(cMetadatos, cStreaming, ctx, reader)
		}
	}
}

func menuTipos(cMetadatos pb.MetadatosServiceClient, cStreaming pb.StreamingServiceClient, ctx context.Context, reader *bufio.Reader) {
	for {
		fmt.Println("\n======= Spotify: Tipos de Audio =======")
		fmt.Println("1. Musica")
		fmt.Println("2. Podcast")
		fmt.Println("3. Audiolibro")
		fmt.Println("4. Ruido Blanco")
		fmt.Println("5. Atrás")
		fmt.Print("Seleccione una categoría: ")

		t, _ := reader.ReadString('\n')
		opcion := strings.TrimSpace(t)

		if opcion == "5" {
			return
		}

		categorias := map[string]string{
			"1": "Musica",
			"2": "Podcast",
			"3": "Audiolibro",
			"4": "RuidoBlanco",
		}

		nombreCategoria, existe := categorias[opcion]
		if !existe {
			fmt.Println("Opción no válida.")
			continue
		}

		res, err := cMetadatos.ListarAudiosPorTipo(ctx, &pb.TipoAudioRequest{Tipo: nombreCategoria})
		if err != nil {
			fmt.Printf("Error al obtener lista: %v\n", err)
			continue
		}

		fmt.Printf("\n--- Lista de %s ---\n", nombreCategoria)
		for i, audio := range res.Audios {
			fmt.Printf("%d. %s\n", i+1, audio.Titulo)
		}
		fmt.Printf("%d. Atrás\n", len(res.Audios)+1)
		fmt.Print("Seleccione un audio para ver detalles: ")

		a, _ := reader.ReadString('\n')
		idxStr := strings.TrimSpace(a)
		idx, _ := strconv.Atoi(idxStr)

		if idx == len(res.Audios)+1 {
			continue
		}

		if idx > 0 && idx <= len(res.Audios) {
			audioSeleccionado := res.Audios[idx-1]
			verDetallesYReproducir(audioSeleccionado, cStreaming, ctx, reader)
		}
	}
}

func verDetallesYReproducir(audio *pb.AudioMetadata, cStreaming pb.StreamingServiceClient, ctx context.Context, reader *bufio.Reader) {
	fmt.Println("\n======= DETALLES DEL AUDIO =======")
	fmt.Printf("• Título: %s\n", audio.GetTitulo())
	fmt.Printf("• Autor/Artista: %s\n", audio.GetAutor())
	fmt.Printf("• Duración: %s\n", audio.GetDuracion())
	if audio.GetGenero() != "" {
		fmt.Printf("• Género: %s\n", audio.GetGenero())
	}
	if audio.GetAlbum() != "" {
		fmt.Printf("• Álbum: %s\n", audio.GetAlbum())
	}
	if audio.GetNombreEpisodio() != "" {
		fmt.Printf("• Nombre Episodio: %s\n", audio.GetNombreEpisodio())
	}
	if audio.GetNarrador() != "" {
		fmt.Printf("• Narrador: %s\n", audio.GetNarrador())
	}
	if audio.GetIsbn() != "" {
		fmt.Printf("• ISBN: %s\n", audio.GetIsbn())
	}
	if audio.GetFuenteSonido() != "" {
		fmt.Printf("• Fuente: %s\n", audio.GetFuenteSonido())
	}

	fmt.Println("\n1. Reproducir")
	fmt.Println("2. Atrás")
	fmt.Print("Seleccione: ")

	op, _ := reader.ReadString('\n')
	if strings.TrimSpace(op) != "1" {
		return
	}

	fmt.Println("\nReproduciendo... [Presiona ENTER para detener]")

	pararStreaming := make(chan bool)

	stream, err := cStreaming.DescargarAudio(ctx, &pb.StreamRequest{IdAudio: audio.Id})
	if err != nil {
		fmt.Printf("Error de streaming: %v\n", err)
		return
	}

	pipeReader, pipeWriter := io.Pipe()
	canalSinc := make(chan struct{})

	go util.DecodificarReproducir(pipeReader, canalSinc)
	go util.RecibirAudio(stream, pipeWriter, canalSinc)
	go func() {
		bufio.NewReader(os.Stdin).ReadBytes('\n')
		pararStreaming <- true
	}()

	select {
	case <-canalSinc:
		fmt.Println("\nCanción terminada.")
	case <-pararStreaming:
		fmt.Println("\nReproducción interrumpida por el usuario.")
		pipeWriter.Close()
	}

	fmt.Println("Volviendo al menú...")
}

func leerLinea(reader *bufio.Reader) string {
	linea, _ := reader.ReadString('\n')
	return strings.TrimSpace(linea)
}
