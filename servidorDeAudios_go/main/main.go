package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	capacontroladores "almacenamiento/capaControladores"
	capafachada "almacenamiento/capaFachada/fachada"

	pb "example.com/serviciosAudio" // contrato gRPC

	"google.golang.org/grpc"
)

func main() {
	// 1. Inicializar la Fachada (RabbitMQ + Repo)
	fachada := capafachada.NuevaFachadaAlmacenamiento()

	fachada.GetRepo().InicializarDuraciones()

	// 2. Inicializar el Controlador REST de almacenamiento
	controlador := capacontroladores.ControladorAlmacenamientoCanciones{
		Fachada: fachada,
	}

	// 3. Inicializar servidor gRPC
	grpcServer := grpc.NewServer()

	servidorMetadatos := &capacontroladores.ServidorMetadatos{
		Fachada: fachada,
	}
	pb.RegisterMetadatosServiceServer(grpcServer, servidorMetadatos)

	// 4. Arrancar gRPC en puerto 50051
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

	// 5. Definir las rutas HTTP (REST)
	http.HandleFunc("/canciones/almacenamiento", controlador.AlmacenarAudioCancion)
	http.HandleFunc("/canciones/listar", controlador.ListarAudiosCanciones)
	http.HandleFunc("/canciones/generos", controlador.ListarGeneros)

	// 6. Iniciar el servidor HTTP en el puerto 5000
	puerto := ":5000"
	fmt.Printf("🚀 Servidor HTTP ALMACENAMIENTO activo en el puerto %s\n", puerto)
	fmt.Println("📍 Endpoint almacenar: http://localhost:5000/canciones/almacenamiento")
	fmt.Println("📍 Endpoint listar: http://localhost:5000/canciones/listar")
	fmt.Println("📍 Endpoint preferencias: http://localhost:5000/referencias?id=123")
	fmt.Println("📍 Endpoint generos: http://localhost:5000/canciones/generos")

	if err := http.ListenAndServe(puerto, nil); err != nil {
		log.Fatalf("Error al iniciar el servidor HTTP: %v", err)
	}
}
