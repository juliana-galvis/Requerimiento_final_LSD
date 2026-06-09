package capaaccesodatos

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/tcolgate/mp3"
)

type Cancion struct {
	Id        int               `json:"id"`
	Titulo    string            `json:"titulo"`
	TipoAudio string            `json:"tipoAudio"` // Adición polimórfica
	Artista   string            `json:"artista"`   // Mapeado automáticamente para retrocompatibilidad
	Genero    string            `json:"genero"`    // Mapeado automáticamente para retrocompatibilidad
	Metadatos map[string]string `json:"metadatos"` // Almacena el mapa completo clave-valor
	Ruta      string            `json:"ruta"`
	Duracion  string            `json:"duracion"`
}

type RepositorioCanciones struct {
	mu        sync.Mutex
	canciones []Cancion
	nextId    int
}

var (
	instancia *RepositorioCanciones
	once      sync.Once
)

func GetRepositorioCanciones() *RepositorioCanciones {
	once.Do(func() {
		instancia = &RepositorioCanciones{
			canciones: []Cancion{},
			nextId:    1,
		}
	})
	return instancia
}

func (r *RepositorioCanciones) GuardarCancion(titulo, tipoAudio string, metadatos map[string]string, data []byte) (Cancion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	rootPath := filepath.Join(".", "audios")
	os.MkdirAll(rootPath, os.ModePerm)

	// Extraer valores básicos de compatibilidad para el nombre de archivo de disco
	artistaComun := metadatos["artistaPrincipal"]
	if artistaComun == "" {
		artistaComun = metadatos["nombrePodcast"]
	}
	if artistaComun == "" {
		artistaComun = metadatos["autor"]
	}
	if artistaComun == "" {
		artistaComun = "Desconocido"
	}

	fileName := fmt.Sprintf("%s_%s_%s.mp3", titulo, tipoAudio, artistaComun)
	filePath := filepath.Join(rootPath, fileName)

	err := os.WriteFile(filePath, data, 0644)
	if err != nil {
		return Cancion{}, fmt.Errorf("error al guardar archivo: %v", err)
	}

	// CORRECCIÓN CRÍTICA: Convertir la ruta relativa a absoluta para evitar fallos gRPC distributed
	rutaAbsoluta, err := filepath.Abs(filePath)
	if err != nil {
		rutaAbsoluta = filePath // Respaldo por si falla la conversión
	}

	duracion, err := obtenerDuracionMP3(filePath)
	if err != nil {
		duracion = "Desconocida"
	}

	// Asignar los campos Artista y Genero dinámicamente según el Tipo de Audio
	var artistaFinal, generoFinal string
	switch tipoAudio {
	case "Musica":
		artistaFinal = metadatos["artistaPrincipal"]
		generoFinal = metadatos["generoMusical"]
	case "Podcast":
		artistaFinal = metadatos["host"]
		generoFinal = "Podcast"
	case "Audiolibro":
		artistaFinal = metadatos["autor"]
		generoFinal = "Audiolibro"
	case "RuidoBlanco":
		artistaFinal = metadatos["fuenteAudio"]
		generoFinal = "Meditación"
	}

	nueva := Cancion{
		Id:        r.nextId,
		Titulo:    titulo,
		TipoAudio: tipoAudio,
		Artista:   artistaFinal,
		Genero:    generoFinal,
		Metadatos: metadatos,
		Ruta:      rutaAbsoluta, // <-- Guardamos la ubicación raíz real del sistema
		Duracion:  duracion,
	}
	r.canciones = append(r.canciones, nueva)
	r.nextId++

	return nueva, nil
}

func (r *RepositorioCanciones) ListarCanciones() ([]Cancion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.canciones, nil
}

func (r *RepositorioCanciones) ListarGeneros() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	generos := map[string]bool{}
	for _, c := range r.canciones {
		if c.Genero != "" {
			generos[c.Genero] = true
		}
	}

	var lista []string
	for g := range generos {
		lista = append(lista, g)
	}
	return lista
}

func obtenerDuracionMP3(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	d := mp3.NewDecoder(f)
	var frame mp3.Frame
	var skipped int
	var duracion float64

	for {
		if err := d.Decode(&frame, &skipped); err != nil {
			if err == io.EOF {
				break
			}
			return "", err
		}
		duracion += frame.Duration().Seconds()
	}

	minutos := int(duracion) / 60
	segundos := int(duracion) % 60
	return fmt.Sprintf("%d:%02d", minutos, segundos), nil
}

func (r *RepositorioCanciones) InicializarDuraciones() {
	for i, c := range r.canciones {
		if c.Duracion == "" {
			duracion, err := obtenerDuracionMP3(c.Ruta)
			if err != nil {
				duracion = "Desconocida"
			}
			r.canciones[i].Duracion = duracion
			fmt.Printf("Duración inicializada para %s: %s\n", c.Titulo, duracion)
		}
	}
}
