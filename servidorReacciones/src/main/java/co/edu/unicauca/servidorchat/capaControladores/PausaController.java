package co.edu.unicauca.servidorchat.capaControladores;

import co.edu.unicauca.servidorchat.capaFachadaServices.DTO.PausaDTO;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.messaging.handler.annotation.MessageMapping;
import org.springframework.messaging.simp.SimpMessagingTemplate;
import org.springframework.stereotype.Controller;

import java.util.Date;

@Controller
public class PausaController {

    @Autowired
    private SimpMessagingTemplate simpMessagingTemplate;

    @MessageMapping("/enviarPausa")
    public void enviarPausa(PausaDTO pausa) {
        pausa.setFechaGeneracion(new Date());

        // Formateamos el mensaje según el estado
        String estado = pausa.getEnPausa() ? "ha pausado" : "ha reanudado";
        pausa.setNickname(pausa.getNickname() + " " + estado + " la canción");

        // Canal dinámico según idCancion
        simpMessagingTemplate.convertAndSend("/cancion/" + pausa.getIdCancion() + "/pausa", pausa);
    }
}
