package dtos

type CancionAlmacenadaDTORespuesta struct {
	Id       int    `json:"id"`
	Titulo   string `json:"titulo"`
	Artista  string `json:"artista"`
	Genero   string `json:"genero"`
	Duracion string `json:"duracion"`
	Ruta     string `json:"ruta"`
}
