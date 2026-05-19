package co.edu.unicauca.capaDeControladores;

import java.rmi.RemoteException;
import java.rmi.server.UnicastRemoteObject;

import co.edu.unicauca.fachadaServices.DTO.AudioDTO;
import co.edu.unicauca.fachadaServices.DTO.PreferenciasDTORespuesta;

public class CallBackImpl extends UnicastRemoteObject implements CallBackInt {

    public CallBackImpl() throws RemoteException {
        super();
    }

    @Override
    public void notificar(AudioDTO audio, PreferenciasDTORespuesta mensaje) throws RemoteException {
        mostrarMensaje(mensaje);
        mostrarNotificacionReproduccion(audio);
    }

    private void mostrarMensaje(PreferenciasDTORespuesta mensaje) {
        System.out.println("==Preferencias del usuario==");
        System.out.println("\nGéneros");
        mensaje.getPreferenciasGeneros().forEach(genero -> {
            System.out.println(
                    genero.getNombreGenero() + " Cantidad de veces escuchado: " + genero.getNumeroPreferencias());
        });
        System.out.println("\nArtistas");
        mensaje.getPreferenciasArtistas().forEach(artista -> {
            System.out.println(
                    artista.getNombreArtista() + " Cantidad de veces escuchado: " + artista.getNumeroPreferencias());
        });
    }

    private void mostrarNotificacionReproduccion(AudioDTO audio) {
        System.out.println("\n==Notificación de reproducción==");
        System.out.println("Audio ID: " + audio.getIdAudio());
        System.out.println("Título: " + audio.getMetadatos().getTitulo());
        System.out.println("Fecha/Hora: " + audio.getFechaHoraReproduccion());
    }

}