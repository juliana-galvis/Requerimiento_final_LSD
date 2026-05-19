package co.edu.unicauca.infoii.correo.DTOs;

import java.io.Serializable;

import lombok.AllArgsConstructor;
import lombok.NoArgsConstructor;
import lombok.Getter;
import lombok.Setter;

@Getter
@Setter
@AllArgsConstructor
@NoArgsConstructor
public class CancionAlmacenarDTOInput implements Serializable {	
 private String id;          // ID del audio
    private String titulo;      // Título de la canción
    private String artista;     // Artista
    private String genero;      // Género
    private String fechaHora;   // Fecha y hora del registro
    private String frase;       // Frase motivadora
    private String mensaje;     // Mensaje adicional (ej. "Nueva canción almacenada")
}