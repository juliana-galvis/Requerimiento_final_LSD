package capacontroladores

import (
	dtos "almacenamiento/capaFachada/DTOs"
	capafachada "almacenamiento/capaFachada/fachada"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type ControladorAlmacenamientoCanciones struct {
	Fachada *capafachada.FachadaAlmacenamiento
}

func (thisC *ControladorAlmacenamientoCanciones) AlmacenarAudioCancion(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(50 << 20)
	if err != nil {
		http.Error(w, "Error parseando formulario: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		fmt.Println("Error leyendo archivo:", err)
		http.Error(w, "Error leyendo el archivo: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Error leyendo contenido: "+err.Error(), http.StatusInternalServerError)
		return
	}

	titulo := r.FormValue("titulo")
	tipoAudio := r.FormValue("tipoAudio")

	// Construir mapa de metadatos según lo enviado por el admin.js
	metadatos := make(map[string]string)

	switch tipoAudio {
	case "Musica":
		metadatos["artistaPrincipal"] = r.FormValue("artistaPrincipal")
		metadatos["album"] = r.FormValue("album")
		metadatos["generoMusical"] = r.FormValue("generoMusical")
	case "Podcast":
		metadatos["nombrePodcast"] = r.FormValue("nombrePodcast")
		metadatos["tituloEpisodio"] = r.FormValue("tituloEpisodio")
		metadatos["host"] = r.FormValue("host")
	case "Audiolibro":
		metadatos["tituloLibro"] = r.FormValue("tituloLibro")
		metadatos["autor"] = r.FormValue("autor")
		metadatos["narrador"] = r.FormValue("narrador")
	case "RuidoBlanco":
		metadatos["tipoSonido"] = r.FormValue("tipoSonido")
		metadatos["fuenteAudio"] = r.FormValue("fuenteAudio")
		metadatos["usoSugerido"] = r.FormValue("usoSugerido")
	}

	respuesta, err := thisC.Fachada.GuardarCancion(dtos.CancionAlmacenarDTOInput{
		Titulo:    titulo,
		TipoAudio: tipoAudio,
		Metadatos: metadatos,
	}, data)

	if err != nil {
		http.Error(w, "Error guardando canción: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respuesta)
}

// ListarAudiosCanciones y ListarGeneros se mantienen exactamente IGUALES.
func (c *ControladorAlmacenamientoCanciones) ListarAudiosCanciones(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Capturar el parámetro '?tipo=' enviado desde funciones.js
	tipoFiltro := r.URL.Query().Get("tipo")

	// 2. Obtener todas las canciones desde la fachada
	canciones, err := c.Fachada.ListarCanciones()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "No se pudieron listar los audios"}`))
		return
	}

	// 3. Si viene un filtro específico (y no es vacío, "Todos" o "todos"), filtramos el arreglo
	var cancionesFiltradas []dtos.CancionAlmacenadaDTORespuesta
	for _, audio := range canciones {
		// Validamos contra TipoAudio (ej: "Musica") o contra el Genero (ej: "Reggaeton") por si acaso
		if tipoFiltro == "" || strings.EqualFold(tipoFiltro, "Todos") ||
			strings.EqualFold(audio.TipoAudio, tipoFiltro) || strings.EqualFold(audio.Genero, tipoFiltro) {
			cancionesFiltradas = append(cancionesFiltradas, audio)
		}
	}

	// 4. Responder con el arreglo correctamente filtrado (o vacío si no hay coincidencias)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(cancionesFiltradas)
}

func (thisC *ControladorAlmacenamientoCanciones) ListarGeneros(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	generos := thisC.Fachada.ListarGeneros()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(generos)
}
