package capacontroladores

import (
	dtos "almacenamiento/capaFachada/DTOs"
	capafachada "almacenamiento/capaFachada/fachada"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

	file, _, err := r.FormFile("file") // usamos "_" para ignorar handler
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
	artista := r.FormValue("artista")
	genero := r.FormValue("genero")

	respuesta, err := thisC.Fachada.GuardarCancion(dtos.CancionAlmacenarDTOInput{
		Titulo:  titulo,
		Artista: artista,
		Genero:  genero,
	}, data)

	if err != nil {
		http.Error(w, "Error guardando canción: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respuesta)
}

func (thisC *ControladorAlmacenamientoCanciones) ListarAudiosCanciones(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	lista, err := thisC.Fachada.ListarCanciones()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "Error al listar canciones: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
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
