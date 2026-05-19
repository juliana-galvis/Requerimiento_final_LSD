package componenteRMI

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type InfoReproduccion struct {
	IdAudio              string        `json:"idAudio"`
	Titulo               string        `json:"titulo"`
	Artista              string        `json:"artista"`
	Genero               string        `json:"genero"`
	FechaHoraReproducc   string        `json:"fechaHoraReproduccion"`
	PreferenciasGeneros  []PrefGenero  `json:"preferenciasGeneros"`
	PreferenciasArtistas []PrefArtista `json:"preferenciasArtistas"`
}

type PrefGenero struct {
	NombreGenero       string `json:"nombreGenero"`
	NumeroPreferencias int    `json:"numeroPreferencias"`
}

type PrefArtista struct {
	NombreArtista      string `json:"nombreArtista"`
	NumeroPreferencias int    `json:"numeroPreferencias"`
}

type GestorPreferencias struct {
	mu       sync.Mutex
	generos  map[string]int
	artistas map[string]int
}

func NuevoGestorPreferencias() *GestorPreferencias {
	return &GestorPreferencias{
		generos:  make(map[string]int),
		artistas: make(map[string]int),
	}
}

func (g *GestorPreferencias) RegistrarReproduccion(genero, artista string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.generos[genero]++
	g.artistas[artista]++
}

type ClienteCallbackAdmin struct {
	mu           sync.RWMutex
	callbackURLs []string
	preferencias *GestorPreferencias
}

func NuevoClienteCallbackAdmin() *ClienteCallbackAdmin {
	return &ClienteCallbackAdmin{
		preferencias: NuevoGestorPreferencias(),
	}
}

func (c *ClienteCallbackAdmin) RegistrarCallback(url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.callbackURLs = append(c.callbackURLs, url)
	log.Printf("✅ Callback del administrador registrado en: %s", url)
}

func (c *ClienteCallbackAdmin) NotificarReproduccion(idAudio, titulo, artista, genero string) {
	c.preferencias.RegistrarReproduccion(genero, artista)

	c.mu.RLock()
	urls := append([]string{}, c.callbackURLs...)
	c.mu.RUnlock()

	if len(urls) == 0 {
		log.Println("No hay administradores conectados para notificar la reproducción")
		return
	}

	info := InfoReproduccion{
		IdAudio:            idAudio,
		Titulo:             titulo,
		Artista:            artista,
		Genero:             genero,
		FechaHoraReproducc: time.Now().Format("2006-01-02 15:04:05"),
	}

	jsonData, err := json.Marshal(info)
	if err != nil {
		log.Printf("Error serializando notificación: %v", err)
		return
	}

	for _, url := range urls {
		go func(u string) {
			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Post(u+"/notificar", "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				log.Printf("Error notificando al administrador en %s: %v", u, err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				log.Printf("✅ Administrador notificado en %s: reproducción de '%s' (ID: %s)", u, titulo, idAudio)
			} else {
				log.Printf("El administrador %s respondió con código %d", u, resp.StatusCode)
			}
		}(url)
	}
}

func ExponerEndpointRegistro(cliente *ClienteCallbackAdmin, puerto string) {
	mux := http.NewServeMux()

	mux.HandleFunc("/admin/registrar-callback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}

		var body struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.URL == "" {
			http.Error(w, "Se requiere {\"url\": \"http://...\"}", http.StatusBadRequest)
			return
		}

		cliente.RegistrarCallback(body.URL)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"mensaje": "Callback registrado correctamente"}`)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status": "ok", "servicio": "servidor-streaming"}`)
	})

	go func() {
		log.Printf("🔔 Endpoint de registro de callback activo en :%s", puerto)
		log.Printf("   Admin debe hacer POST a http://IP_DEBIAN:%s/admin/registrar-callback", puerto)
		log.Printf("   Body: {\"url\": \"http://IP_WINDOWS:PUERTO_CALLBACK\"}")
		if err := http.ListenAndServe(":"+puerto, mux); err != nil {
			log.Printf("Error en servidor HTTP de callbacks: %v", err)
		}
	}()
}
