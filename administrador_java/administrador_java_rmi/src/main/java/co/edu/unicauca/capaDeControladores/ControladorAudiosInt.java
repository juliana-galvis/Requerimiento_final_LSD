package co.edu.unicauca.capaDeControladores;

import java.rmi.Remote;
import java.rmi.RemoteException;
import java.util.List;

import co.edu.unicauca.fachadaServices.DTO.AudioDTO;
import co.edu.unicauca.fachadaServices.DTO.MetadatosDTO;

public interface ControladorAudiosInt extends Remote {

    /**
     * Almacena un audio en el servidor de audios y metadatos.
     *
     * @param rutaArchivoLocal ruta al MP3 en la máquina del administrador
     * @param metadatos        título, artista y género
     */
    void almacenarAudio(String rutaArchivoLocal, MetadatosDTO metadatos) throws RemoteException;

    List<AudioDTO> listarAudios() throws RemoteException;

    List<String> listarGeneros() throws RemoteException;
}
