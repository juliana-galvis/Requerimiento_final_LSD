package co.edu.unicauca.main;

import java.rmi.Naming;
import java.rmi.registry.LocateRegistry;
import java.util.List;

import co.edu.unicauca.capaDeControladores.CallBackImpl;
import co.edu.unicauca.capaDeControladores.ControladorAudiosImpl;
import co.edu.unicauca.componenteCallbackHTTP.ServidorCallbackHTTP;
import co.edu.unicauca.fachadaServices.FachadaAdministrador;
import co.edu.unicauca.fachadaServices.DTO.AudioDTO;
import co.edu.unicauca.fachadaServices.DTO.MetadatosDTO;
import co.edu.unicauca.utilidades.UtilidadesConsola;

public class MainAdmin {

    private static final String IP_SERVIDOR_AUDIOS = "192.168.18.54";
    private static final String IP_SERVIDOR_STREAMING = "192.168.18.54";
    private static final String IP_ADMIN = "192.168.18.32";

    public static void main(String[] args) {
        // Leer puertos desde argumentos
        int puertoCallback = args.length > 0 ? Integer.parseInt(args[0]) : 9090;
        int puertoRMI = args.length > 1 ? Integer.parseInt(args[1]) : 1099;

        System.out.println("=======================================");
        System.out.println("   Administrador — Spotify Unicauca    ");
        System.out.println("=======================================");
        System.out.println("Servidor de audios   : http://" + IP_SERVIDOR_AUDIOS + ":5000");
        System.out.println("Servidor de streaming: http://" + IP_SERVIDOR_STREAMING + ":8080");
        System.out.println("Callback admin       : http://" + IP_ADMIN + ":" + puertoCallback);
        System.out.println();

        try {
            FachadaAdministrador fachada = new FachadaAdministrador(
                    "http://" + IP_SERVIDOR_AUDIOS + ":5000",
                    "http://" + IP_SERVIDOR_STREAMING + ":8080");

            publicarRMI(fachada, puertoRMI);

            ServidorCallbackHTTP servidorCallback = new ServidorCallbackHTTP(puertoCallback);
            servidorCallback.iniciar();

            String urlCallbackAdmin = "http://" + IP_ADMIN + ":" + puertoCallback;
            fachada.registrarCallbackEnStreaming(urlCallbackAdmin);
            mostrarMenu(fachada);

        } catch (Exception e) {
            System.err.println("Error crítico al iniciar el administrador:");
            e.printStackTrace();
        }
    }

    private static void mostrarMenu(FachadaAdministrador fachada) {
        boolean salir = false;
        while (!salir) {
            System.out.println("\n--- MENU DEL ADMINISTRADOR ---");
            System.out.println("1. Almacenar un audio");
            System.out.println("2. Listar audios");
            System.out.println("3. Listar géneros/tipos de audio");
            System.out.println("4. Salir");
            System.out.print("Seleccione una opción: ");

            int opcion = UtilidadesConsola.leerEntero();

            switch (opcion) {
                case 1 -> almacenarAudio(fachada);
                case 2 -> listarAudios(fachada);
                case 3 -> listarGeneros(fachada);
                case 4 -> {
                    System.out.println("\nCerrando el administrador...");
                    salir = true;
                }
                default -> System.out.println("Opción no válida. Intente de nuevo.");
            }
        }
    }

    private static void almacenarAudio(FachadaAdministrador fachada) {
        System.out.println("\n-- Almacenar nuevo audio --");

        System.out.print("Titulo   : ");
        String titulo = UtilidadesConsola.leerCadena();

        System.out.print("Artista  : ");
        String artista = UtilidadesConsola.leerCadena();

        System.out.print("Genero (Musica / Podcast / Audiolibro / RuidoBlanco): ");
        String genero = UtilidadesConsola.leerCadena();

        System.out.print("Ruta del archivo MP3 (Enter para registrar solo metadatos): ");
        String ruta = UtilidadesConsola.leerCadena();

        MetadatosDTO metadatos = new MetadatosDTO(titulo, artista, genero);
        try {
            fachada.almacenarCancion(ruta, metadatos);
        } catch (Exception e) {
            System.out.println("Error al almacenar: " + e.getMessage());
        }
    }

    private static void listarAudios(FachadaAdministrador fachada) {
        System.out.println("\n-- Lista de audios --");
        try {
            List<AudioDTO> audios = fachada.listarCanciones();
            if (audios == null || audios.isEmpty()) {
                System.out.println("  (No hay audios registrados todavia)");
            } else {
                System.out.printf("  %-5s %-25s %-25s %-15s%n", "ID", "Titulo", "Artista", "Genero");
                System.out.println("  " + "-".repeat(72));
                for (AudioDTO a : audios) {
                    System.out.printf("  %-5s %-25s %-25s %-15s%n",
                            a.getIdAudio(),
                            a.getMetadatos().getTitulo(),
                            a.getMetadatos().getArtista(),
                            a.getMetadatos().getGenero());
                }
            }
        } catch (Exception e) {
            System.out.println("Error al listar audios: " + e.getMessage());
        }
    }

    private static void listarGeneros(FachadaAdministrador fachada) {
        System.out.println("\n-- Generos/Tipos de audio disponibles --");
        try {
            List<String> generos = fachada.listarGeneros();
            if (generos == null || generos.isEmpty()) {
                System.out.println("  (No hay generos registrados todavia)");
            } else {
                generos.forEach(g -> System.out.println("  * " + g));
            }
        } catch (Exception e) {
            System.out.println("Error al listar generos: " + e.getMessage());
        }
    }

    private static void publicarRMI(FachadaAdministrador fachada, int puertoRMI) {
        try {
            LocateRegistry.createRegistry(puertoRMI);
            ControladorAudiosImpl controlador = new ControladorAudiosImpl(fachada);
            CallBackImpl callBack = new CallBackImpl();
            Naming.rebind("rmi://localhost:" + puertoRMI + "/ControladorAudios", controlador);
            Naming.rebind("rmi://localhost:" + puertoRMI + "/CallBack", callBack);
            System.out.println("Objetos RMI publicados en localhost:" + puertoRMI);
        } catch (Exception e) {
            System.out.println("Aviso RMI (puede que el puerto ya esté en uso): " + e.getMessage());
        }
    }
}
