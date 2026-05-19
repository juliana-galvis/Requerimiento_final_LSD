package capacontroladores

import (
	capaFachada "servidorDeStreaming/capaFachada"

	pb "example.com/serviciosAudio"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ServidorStreaming struct {
	pb.UnimplementedStreamingServiceServer
	fachada *capaFachada.FachadaStreaming
}

func NuevoServidorStreaming(fachada *capaFachada.FachadaStreaming) *ServidorStreaming {
	return &ServidorStreaming{fachada: fachada}
}

func (s *ServidorStreaming) DescargarAudio(req *pb.StreamRequest, stream pb.StreamingService_DescargarAudioServer) error {
	idAudio := req.IdAudio

	if idAudio == "" {
		return status.Errorf(codes.InvalidArgument, "El ID del audio no puede estar vacío")
	}

	err := s.fachada.EnviarFragmentosAudio(idAudio, stream)
	if err != nil {
		return status.Errorf(codes.Internal, "Error durante el streaming: %v", err)
	}

	return nil
}
