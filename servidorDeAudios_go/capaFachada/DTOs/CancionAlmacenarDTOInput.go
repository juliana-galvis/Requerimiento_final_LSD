package dtos

type CancionAlmacenarDTOInput struct {
	Titulo    string            `json:"titulo"`
	TipoAudio string            `json:"tipoAudio"` // "Musica", "Podcast", "Audiolibro", "RuidoBlanco"
	Metadatos map[string]string `json:"metadatos"` // Mapa flexible para atributos polimórficos
}
