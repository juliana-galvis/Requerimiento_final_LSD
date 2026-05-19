package co.edu.unicauca.fachadaServices.DTO;

import java.io.Serializable;
import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@AllArgsConstructor
@NoArgsConstructor
public class AudioDTO implements Serializable {
    private String idAudio; 
    private MetadatosDTO metadatos; 
    private String fechaHoraReproduccion; 
}
