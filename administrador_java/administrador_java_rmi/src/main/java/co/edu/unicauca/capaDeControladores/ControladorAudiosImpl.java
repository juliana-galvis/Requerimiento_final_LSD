package co.edu.unicauca.capaDeControladores;

import java.rmi.server.UnicastRemoteObject;
import java.rmi.RemoteException;
import java.util.List;

import co.edu.unicauca.fachadaServices.FachadaAdministrador;
import co.edu.unicauca.fachadaServices.DTO.AudioDTO;
import co.edu.unicauca.fachadaServices.DTO.MetadatosDTO;

public class ControladorAudiosImpl extends UnicastRemoteObject implements ControladorAudiosInt {

    private final FachadaAdministrador fachada;

    public ControladorAudiosImpl(FachadaAdministrador fachada) throws RemoteException {
        super();
        this.fachada = fachada;
    }

    /**
     * Almacena un audio en el ServidorDeAudiosMetadatos via REST.
     *
     * @param rutaArchivoLocal ruta al MP3 en la máquina del administrador
     * @param metadatos        título, artista y género
     */
    @Override
    public void almacenarAudio(String rutaArchivoLocal, MetadatosDTO metadatos) throws RemoteException {
        System.out.println("\n[Eco] almacenarAudio() — título: " + metadatos.getTitulo()
                + " | artista: " + metadatos.getArtista()
                + " | género: " + metadatos.getGenero());
        fachada.almacenarCancion(rutaArchivoLocal, metadatos);
    }

    @Override
    public List<AudioDTO> listarAudios() throws RemoteException {
        System.out.println("[Eco] listarAudios()");
        return fachada.listarCanciones();
    }

    @Override
    public List<String> listarGeneros() throws RemoteException {
        System.out.println("[Eco] listarGeneros()");
        return fachada.listarGeneros();
    }
}
