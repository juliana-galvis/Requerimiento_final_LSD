package co.edu.unicauca.servidorchat.capaFachadaServices.DTO;

import lombok.Data;
import lombok.NoArgsConstructor;
import java.util.Date;

@Data
@NoArgsConstructor
public class ReaccionDTO {
    private String nickname;
    private String tipoReaccion;
    private Integer idCancion;
    private Date fechaGeneracion;
}
