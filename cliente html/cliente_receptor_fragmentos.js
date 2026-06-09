const { StreamRequest } = require('./stubs_generados/audio_pb.js');
const { StreamingServiceClient } = require('./stubs_generados/audio_grpc_web_pb.js');

const ENVOY_HOST = 'http://localhost:8081';
const client = new StreamingServiceClient(ENVOY_HOST);

// Array para almacenar fragmentos de audio
let audioChunks = [];

// Referencia al reproductor <audio>
const audioPlayer = document.getElementById('audio-player');
let _firstFragmentReceived = false;

function iniciar_streaming_cancion(audioId, formato) {
    console.log("Iniciando llamada gRPC-Web a través de Envoy...");

    // Reiniciar estado antes de cada nueva transmisión
    audioChunks = [];
    _firstFragmentReceived = false;

    // Crear la petición
    const request = new StreamRequest();

    request.setIdAudio(String(audioId));

    const bytes = request.serializeBinary();

    console.log("audioId:", audioId);
    console.log("getIdAudio():", request.getIdAudio());
    console.log("bytes:", bytes);
    console.log("bytes.length:", bytes.length);

    const stream = client.descargarAudio(request, {});

    // Manejo de fragmentos recibidos
    stream.on('data', (response) => {
        const data = response.getData_asU8();
        console.log(`Fragmento recibido. Tamaño: ${data.length} bytes`);

        audioChunks.push(data);

        if (!_firstFragmentReceived) {
            _firstFragmentReceived = true;
            if (audioPlayer) {
                audioPlayer.style.display = '';
            }
            if (typeof window !== 'undefined' && window.__writeAudioLog) {
                window.__writeAudioLog('Primer fragmento recibido. Reproductor mostrado.', 'success');
            }
        }
    });

    // Manejo del final del stream
    stream.on('end', () => {
        console.log('✅ Transmisión finalizada. Preparando reproducción...');

        // Combinar fragmentos en un Blob
        const audioBlob = new Blob(audioChunks, { type: `audio/${formato}` });
        const audioUrl = URL.createObjectURL(audioBlob);

        if (audioPlayer) {
            audioPlayer.src = audioUrl;
            audioPlayer.play()
                .then(() => {
                    console.log('▶️ Reproducción iniciada con éxito.');
                })
                .catch(error => {
                    console.error('❌ Error al iniciar reproducción automática. Intente dar clic en el reproductor.', error);
                });
        }

        // Reset para futuras transmisiones
        audioChunks = [];
        _firstFragmentReceived = false;
    });

    // Manejo de errores
    stream.on('error', (err) => {
        console.error('ERROR en la comunicación gRPC-Web:', err);
        if (typeof window !== 'undefined' && window.__writeAudioLog) {
            window.__writeAudioLog('ERROR en la comunicación gRPC-Web: ' + err.message, 'error');
        }
    });
}

// Exportar implementación al objeto global window
if (typeof window !== 'undefined') {
    window.iniciar_streaming_cancion = iniciar_streaming_cancion;
    console.log('Exported iniciar_streaming_cancion to window');
}
