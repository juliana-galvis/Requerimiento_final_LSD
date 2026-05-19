package main

import (
	"context"

	menu "cliente/vistas"

	pb "example.com/serviciosAudio"

	"google.golang.org/grpc"
)

func main() {
	//Conexión al Servidor de Metadatos (Puerto 50051)
	connMetadatos, _ := grpc.Dial("localhost:50051", grpc.WithInsecure())
	defer connMetadatos.Close()
	clientMetadatos := pb.NewMetadatosServiceClient(connMetadatos)

	//Conexión al Servidor de Streaming (Puerto 50052)
	connStreaming, _ := grpc.Dial("localhost:50052", grpc.WithInsecure())
	defer connStreaming.Close()
	clientStreaming := pb.NewStreamingServiceClient(connStreaming)

	ctx := context.Background()

	menu.MostrarMenuLogin(clientMetadatos, clientStreaming, ctx)
}
