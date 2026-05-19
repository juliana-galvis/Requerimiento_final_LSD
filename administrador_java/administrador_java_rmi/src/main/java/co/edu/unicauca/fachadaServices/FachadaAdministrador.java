package co.edu.unicauca.fachadaServices;

import java.io.*;
import java.net.HttpURLConnection;
import java.net.URL;
import java.rmi.RemoteException;
import java.util.ArrayList;
import java.util.List;
import org.apache.http.HttpEntity;
import org.apache.http.HttpResponse;
import org.apache.http.client.methods.HttpPost;
import org.apache.http.entity.mime.MultipartEntityBuilder;
import org.apache.http.impl.client.CloseableHttpClient;
import org.apache.http.impl.client.HttpClients;
import org.apache.http.util.EntityUtils;

import co.edu.unicauca.fachadaServices.DTO.AudioDTO;
import co.edu.unicauca.fachadaServices.DTO.MetadatosDTO;
import co.edu.unicauca.fachadaServices.DTO.CancionAlmacenadaDTORespuesta;

import com.google.gson.Gson;
import com.google.gson.reflect.TypeToken;
import java.lang.reflect.Type;

public class FachadaAdministrador {

    private final String urlServidorAudios;
    private final String urlServidorStreaming;
    private final Gson gson = new Gson();

    private static final String BOUNDARY = "===AudiosUnicauca===";
    private static final int BUFFER = 8192; // 8 KB por chunk al enviar

    public FachadaAdministrador(String urlServidorAudios, String urlServidorStreaming) {
        this.urlServidorAudios = urlServidorAudios;
        this.urlServidorStreaming = urlServidorStreaming;
    }

    /**
     * Envía metadatos + archivo MP3 al ServidorDeAudiosMetadatos via multipart.
     * Usa streaming chunked para no limitar el tamaño del archivo.
     *
     * @param rutaArchivoLocal ruta al MP3 en Windows, o "" para MP3 mínimo de
     *                         prueba
     * @param metadatos        título, artista y género
     */
    public void almacenarCancion(String rutaArchivoLocal, MetadatosDTO metadatos) throws RemoteException {
        try (CloseableHttpClient client = HttpClients.createDefault()) {
            HttpPost post = new HttpPost(urlServidorAudios + "/canciones/almacenamiento");

            MultipartEntityBuilder builder = MultipartEntityBuilder.create();
            builder.addTextBody("titulo", metadatos.getTitulo());
            builder.addTextBody("artista", metadatos.getArtista());
            builder.addTextBody("genero", metadatos.getGenero());

            if (rutaArchivoLocal != null && !rutaArchivoLocal.isBlank()) {
                builder.addBinaryBody("file", new File(rutaArchivoLocal));
            }

            HttpEntity entity = builder.build();
            post.setEntity(entity);

            HttpResponse response = client.execute(post);
            int statusCode = response.getStatusLine().getStatusCode();

            if (statusCode == 200) {
                String respJson = EntityUtils.toString(response.getEntity());
                System.out.println("✅ Audio \"" + metadatos.getTitulo() + "\" almacenado correctamente.");
                System.out.println("   Respuesta del servidor: " + respJson);
            } else {
                String error = EntityUtils.toString(response.getEntity());
                System.out.println("❌ Error al almacenar. Codigo HTTP: " + statusCode);
                System.out.println("   Detalle: " + error);
            }
        } catch (Exception e) {
            throw new RemoteException("Error al almacenar canción: " + e.getMessage(), e);
        }
    }

    public List<AudioDTO> listarCanciones() throws RemoteException {
        List<AudioDTO> lista = new ArrayList<>();
        try {
            String json = hacerGetJson(urlServidorAudios + "/canciones/listar");
            Type listType = new TypeToken<List<CancionAlmacenadaDTORespuesta>>() {
            }.getType();
            List<CancionAlmacenadaDTORespuesta> canciones = gson.fromJson(json, listType);
            if (canciones != null) {
                for (CancionAlmacenadaDTORespuesta c : canciones) {
                    MetadatosDTO m = new MetadatosDTO(c.getTitulo(), c.getArtista(), c.getGenero());
                    lista.add(new AudioDTO(String.valueOf(c.getId()), m, null));
                }
            }
        } catch (Exception e) {
            throw new RemoteException("Error al listar canciones: " + e.getMessage(), e);
        }
        return lista;
    }

    public List<String> listarGeneros() throws RemoteException {
        List<String> generos = new ArrayList<>();
        try {
            String json = hacerGetJson(urlServidorAudios + "/canciones/generos");
            Type listType = new TypeToken<List<String>>() {
            }.getType();
            List<String> resultado = gson.fromJson(json, listType);
            if (resultado != null)
                generos = resultado;
        } catch (Exception e) {
            throw new RemoteException("Error al listar géneros: " + e.getMessage(), e);
        }
        return generos;
    }

    public void registrarCallbackEnStreaming(String urlCallbackAdmin) {
        try {
            String body = "{\"url\": \"" + urlCallbackAdmin + "\"}";
            URL url = new URL(urlServidorStreaming + "/admin/registrar-callback");
            HttpURLConnection conn = (HttpURLConnection) url.openConnection();
            conn.setDoOutput(true);
            conn.setRequestMethod("POST");
            conn.setRequestProperty("Content-Type", "application/json");
            conn.setConnectTimeout(5000);
            conn.setReadTimeout(5000);
            try (OutputStream os = conn.getOutputStream()) {
                os.write(body.getBytes("UTF-8"));
            }
            int codigo = conn.getResponseCode();
            if (codigo == HttpURLConnection.HTTP_OK) {
                System.out.println("✅ Callback registrado en el servidor de streaming.");
                System.out.println("   Las reproducciones se notificaran a: "
                        + urlCallbackAdmin + "/notificar");
            } else {
                System.out.println("⚠️  El streaming respondio con codigo " + codigo);
            }
        } catch (Exception e) {
            System.out.println("⚠️  No se pudo registrar el callback: " + e.getMessage());
            System.out.println("   Verifique que el servidor de streaming este corriendo en: "
                    + urlServidorStreaming);
        }
    }

    private String hacerGetJson(String urlStr) throws IOException {
        URL url = new URL(urlStr);
        HttpURLConnection conn = (HttpURLConnection) url.openConnection();
        conn.setRequestMethod("GET");
        conn.setConnectTimeout(5000);
        conn.setReadTimeout(5000);
        return leerRespuesta(conn);
    }

    private String leerRespuesta(HttpURLConnection conn) throws IOException {
        try (BufferedReader in = new BufferedReader(
                new InputStreamReader(conn.getInputStream(), "UTF-8"))) {
            StringBuilder sb = new StringBuilder();
            String line;
            while ((line = in.readLine()) != null)
                sb.append(line);
            return sb.toString();
        }
    }
}
