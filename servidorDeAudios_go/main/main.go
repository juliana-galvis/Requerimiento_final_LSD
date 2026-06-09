package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	capacontroladores "almacenamiento/capaControladores"
	capafachada "almacenamiento/capaFachada/fachada"

	pb "example.com/serviciosAudio"

	"github.com/rs/cors"
	"google.golang.org/grpc"
)

func main() {
	fachada := capafachada.NuevaFachadaAlmacenamiento()
	fachada.GetRepo().InicializarDuraciones()

	controlador := capacontroladores.ControladorAlmacenamientoCanciones{
		Fachada: fachada,
	}

	grpcServer := grpc.NewServer()
	servidorMetadatos := &capacontroladores.ServidorMetadatos{Fachada: fachada}
	pb.RegisterMetadatosServiceServer(grpcServer, servidorMetadatos)

	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("Error al abrir puerto gRPC: %v", err)
		}
		fmt.Println("🚀 Servidor gRPC Metadatos activo en :50051")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Error al iniciar gRPC: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/canciones/almacenamiento", controlador.AlmacenarAudioCancion)
	mux.HandleFunc("/canciones/listar", controlador.ListarAudiosCanciones)
	mux.HandleFunc("/canciones/generos", controlador.ListarGeneros)

	handler := cors.AllowAll().Handler(mux)

	puerto := ":5000"
	fmt.Printf("🚀 Servidor HTTP ALMACENAMIENTO activo en el puerto %s\n", puerto)
	fmt.Println("📍 Endpoint almacenar: http://localhost:5000/canciones/almacenamiento")
	fmt.Println("📍 Endpoint listar: http://localhost:5000/canciones/listar")
	fmt.Println("📍 Endpoint generos: http://localhost:5000/canciones/generos")

	if err := http.ListenAndServe(puerto, handler); err != nil {
		log.Fatalf("Error al iniciar el servidor HTTP: %v", err)
	}
}
