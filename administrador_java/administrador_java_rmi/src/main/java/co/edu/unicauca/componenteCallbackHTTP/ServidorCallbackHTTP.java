package co.edu.unicauca.componenteCallbackHTTP;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import com.google.gson.Gson;

import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;

public class ServidorCallbackHTTP {

    private final int puerto;
    private final Gson gson = new Gson();

    public ServidorCallbackHTTP(int puerto) {
        this.puerto = puerto;
    }

    public void iniciar() {
        try {
            HttpServer servidor = HttpServer.create(new InetSocketAddress(puerto), 0);

            // Endpoint que recibe la notificación del streaming
            servidor.createContext("/notificar", this::manejarNotificacion);

            // Health-check para verificar que el admin está en línea
            servidor.createContext("/health", exchange -> {
                String respuesta = "{\"status\":\"ok\",\"servicio\":\"administrador-java\"}";
                enviarRespuesta(exchange, 200, respuesta);
            });

            servidor.setExecutor(null);
            servidor.start();

            System.out.println("🔔 Servidor de callbacks HTTP activo en el puerto " + puerto);
            System.out.println("   El streaming notificará a: http://<IP_ADMIN>:" + puerto + "/notificar");

        } catch (IOException e) {
            System.err.println("❌ Error al iniciar servidor de callbacks: " + e.getMessage());
        }
    }

    private void manejarNotificacion(HttpExchange exchange) throws IOException {
        if (!"POST".equalsIgnoreCase(exchange.getRequestMethod())) {
            enviarRespuesta(exchange, 405, "{\"error\":\"Método no permitido\"}");
            return;
        }

        try (InputStream cuerpo = exchange.getRequestBody()) {
            String json = new String(cuerpo.readAllBytes(), StandardCharsets.UTF_8);
            InfoReproduccion info = gson.fromJson(json, InfoReproduccion.class);
            mostrarNotificacion(info);
            enviarRespuesta(exchange, 200, "{\"mensaje\":\"Notificación recibida\"}");
        } catch (Exception e) {
            System.err.println("❌ Error procesando notificación: " + e.getMessage());
            enviarRespuesta(exchange, 500, "{\"error\":\"Error interno\"}");
        }
    }

    private void mostrarNotificacion(InfoReproduccion info) {
        System.out.println("\n=========================================");
        System.out.println("\n--- CALLBACK: NUEVO AUDIO REPRODUCIDO ---");
        System.out.println("ID del audio   : " + info.getIdAudio());
        System.out.println("Título         : " + info.getTitulo());
        System.out.println("Artista        : " + info.getArtista());
        System.out.println("Género         : " + info.getGenero());
        System.out.println("Fecha/Hora     : " + info.getFechaHoraReproduccion());
        System.out.println("-----------------------------------------");
        System.out.print("\nAdministrador> Seleccione una opción: ");
    }

    private void enviarRespuesta(HttpExchange exchange, int codigo, String cuerpo) throws IOException {
        byte[] bytes = cuerpo.getBytes(StandardCharsets.UTF_8);
        exchange.getResponseHeaders().set("Content-Type", "application/json");
        exchange.sendResponseHeaders(codigo, bytes.length);
        try (OutputStream out = exchange.getResponseBody()) {
            out.write(bytes);
        }
    }
}
