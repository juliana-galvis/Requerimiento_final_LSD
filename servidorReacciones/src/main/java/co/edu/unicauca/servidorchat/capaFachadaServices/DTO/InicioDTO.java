package co.edu.unicauca.servidorchat.capaFachadaServices.DTO;

import lombok.Data;
import lombok.NoArgsConstructor;
import java.util.Date;

@Data
@NoArgsConstructor
public class InicioDTO {
    private String nickname;
    private Integer idCancion;
    private Date fechaGeneracion;
}
