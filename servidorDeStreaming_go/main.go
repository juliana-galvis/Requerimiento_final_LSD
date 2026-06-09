package main

import (
	"log"
	"net"
	"os"

	capaaccesodatos "servidorDeStreaming/capaAccesoDatos"
	capacontroladores "servidorDeStreaming/capaControladores"
	capaFachada "servidorDeStreaming/capaFachada"
	componenteRMI "servidorDeStreaming/componenteRMI"

	pb "example.com/serviciosAudio"

	"google.golang.org/grpc"
)

func main() {
	servidorAudios := getEnv("SERVIDOR_AUDIOS_ADDR", "localhost:50051")
	puertoGRPC := getEnv("PUERTO_GRPC", ":50052")
	puertoCallback := getEnv("PUERTO_CALLBACK_HTTP", "8080")

	repo := capaaccesodatos.NuevoRepositorioCanciones(servidorAudios)
	defer repo.Cerrar()
	clienteCallback := componenteRMI.NuevoClienteCallbackAdmin()

	componenteRMI.ExponerEndpointRegistro(clienteCallback, puertoCallback)
	fachada := capaFachada.NuevaFachadaStreaming(repo, clienteCallback)
	streamingServer := capacontroladores.NuevoServidorStreaming(fachada)

	lis, err := net.Listen("tcp", puertoGRPC)
	if err != nil {
		log.Fatalf("Error al abrir puerto gRPC %s: %v", puertoGRPC, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterStreamingServiceServer(grpcServer, streamingServer)

	log.Println("🚀 Servidor de STREAMING activo")
	log.Printf("📡 gRPC escuchando en %s", puertoGRPC)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Error al iniciar servidor gRPC: %v", err)
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
