package dtos

type CancionAlmacenadaDTORespuesta struct {
	Id       int    `json:"id"`
	Titulo   string `json:"titulo"`
	Artista  string `json:"artista"`
	Genero   string `json:"genero"`
	Duracion string `json:"duracion"`
	Ruta     string `json:"ruta"`
	// El tag omitempty evita que estos campos viajen si complican a otros servidores
	TipoAudio string            `json:"tipoAudio,omitempty"`
	Metadatos map[string]string `json:"metadatos,omitempty"`
}
