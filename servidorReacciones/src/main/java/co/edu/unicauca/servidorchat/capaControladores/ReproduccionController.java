package co.edu.unicauca.servidorchat.capaControladores;

import co.edu.unicauca.servidorchat.capaFachadaServices.DTO.InicioDTO;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.messaging.handler.annotation.MessageMapping;
import org.springframework.messaging.simp.SimpMessagingTemplate;
import org.springframework.stereotype.Controller;

import java.util.Date;

@Controller
public class ReproduccionController {

    @Autowired
    private SimpMessagingTemplate simpMessagingTemplate;

    @MessageMapping("/enviarInicio")
    public void enviarInicio(InicioDTO inicio) {
        inicio.setFechaGeneracion(new Date());

        // Formateamos el mensaje
        String mensaje = inicio.getNickname() + " ha comenzado a reproducir la canción";
        inicio.setNickname(mensaje);

        // Canal dinámico según idCancion
        simpMessagingTemplate.convertAndSend("/cancion/" + inicio.getIdCancion() + "/inicio", inicio);
    }
}
