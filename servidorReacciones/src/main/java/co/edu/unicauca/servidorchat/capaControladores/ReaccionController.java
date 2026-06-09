package co.edu.unicauca.servidorchat.capaControladores;

import co.edu.unicauca.servidorchat.capaFachadaServices.DTO.ReaccionDTO;

import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.messaging.handler.annotation.MessageMapping;
import org.springframework.messaging.simp.SimpMessagingTemplate;
import org.springframework.stereotype.Controller;

import java.util.Date;

@Controller
public class ReaccionController {

    @Autowired
    private SimpMessagingTemplate messagingTemplate;

    @MessageMapping("/enviarReaccion")
    public void enviarReaccion(ReaccionDTO reaccion) {

        System.out.println("LLEGÓ REACCIÓN");

        reaccion.setFechaGeneracion(new Date());

        messagingTemplate.convertAndSend(
            "/cancion/" + reaccion.getIdCancion() + "/reacciones",
            reaccion
        );
    }
}
