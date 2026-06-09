package co.edu.unicauca.servidorchat.capaFachadaServices.DTO;

import lombok.Data;
import lombok.NoArgsConstructor;
import java.util.Date;

@Data
@NoArgsConstructor
public class PausaDTO {
    private String nickname;
    private Integer idCancion;
    private Boolean enPausa; // true = pausa, false = reanudación
    private Date fechaGeneracion;
}
