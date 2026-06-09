// funciones.js - streaming + reacciones

// === MENU ===
async function listarAudios() {
    const tipo = document.getElementById("tipo-audio").value;

    try {
        const response = await fetch(`http://localhost:5000/canciones/listar?tipo=${tipo}`);
        if (!response.ok) {
            throw new Error("Error al obtener lista de audios");
        }
        const audios = await response.json();

        // Guardar en variable global
        window.audios = audios;

        // Mostrar en la interfaz
        const div = document.getElementById("lista-audios");
        div.innerHTML = "";
        audios.forEach((audio, i) => {
            const btn = document.createElement("button");
            btn.textContent = audio.titulo;
            btn.onclick = () => verDetalles(i);
            div.appendChild(btn);
        });
    } catch (err) {
        console.error(err);
        alert("No se pudo cargar la lista de audios");
    }
}

function verDetalles(idx) {
    const audio = window.audios[idx];
    window.audioSeleccionado = audio;

    document.getElementById("idCancion").value = audio.id;

    document.getElementById("info-audio").innerText =
        `Título: ${audio.titulo}\nAutor: ${audio.artista}\nDuración: ${audio.duracion}`;

    document.getElementById("detalles-audio").style.display = "block";
}


// === STREAMING ===
function reproducirAudio() {
    if (!window.audioSeleccionado) {
        alert("Primero selecciona un audio.");
        return;
    }

    const audioId = window.audioSeleccionado.id;
    const formato = "mp3";

    // Actualizar automáticamente el id de canción
    document.getElementById("idCancion").value = audioId;

    if (typeof window.iniciar_streaming_cancion === 'function') {
        window.iniciar_streaming_cancion(audioId, formato);

        // Notificar inicio de reproducción
        enviarInicioServidor();

    } else {
        console.error("No se encontró iniciar_streaming_cancion");
    }
}

function pausarAudio() {
    const audio = document.getElementById('audio-player');

    if (audio) {
        audio.pause();

        enviarPausaServidor(true);
    }
}

// --- Helpers y listeners para logging de audio ---
(function() {
    function writeLog(message, level) {
        const d = document.getElementById('log');
        if (!d) return;
        const p = document.createElement('div');
        p.className = level || '';
        const ts = new Date().toLocaleTimeString();
        p.textContent = `[${ts}] ${message}`;
        d.appendChild(p);
        d.scrollTop = d.scrollHeight;
    }

    function attachAudioListeners() {
        const audio = document.getElementById('audio-player');
        if (!audio) {
            writeLog('No se encontró el elemento audio#audio-player.', 'error');
            return;
        }
        audio.addEventListener('play', function() {
            writeLog('Reproducción iniciada (play).', 'success');
            enviarInicioServidor();
        });
        audio.addEventListener('pause', function() {
            writeLog('Reproducción pausada (pause).', 'error');
            enviarPausaServidor(true);
        });
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', attachAudioListeners);
    } else {
        attachAudioListeners();
    }

    if (typeof window !== 'undefined') {
        window.__writeAudioLog = writeLog;
        window.__attachAudioListeners = attachAudioListeners;
    }
})();

// === REACCIONES ===
let clienteCancion = null;

function setConectado(conectado) {
    document.getElementById('btnConectar').disabled = conectado;
    document.getElementById('btnDesconectar').disabled = !conectado;
    document.getElementById('nicknameOrigen').disabled = conectado;
    document.getElementById('idCancion').disabled = conectado;

    document.querySelectorAll('[data-control="reaccion"]').forEach(btn => btn.disabled = !conectado);
    document.querySelectorAll('[data-control="pausa"]').forEach(btn => btn.disabled = !conectado);
    document.querySelectorAll('[data-control="inicio"]').forEach(btn => btn.disabled = !conectado);
}

function conectar() {

    console.log("Conectando a websocket...");

    const socket = new SockJS('http://localhost:9090/ws');
    clienteCancion = Stomp.over(socket);

    clienteCancion.debug = console.log;

    const nickname = document.getElementById('nicknameOrigen').value;

    clienteCancion.connect(
        { nickname: nickname },
        function(frame){
            console.log("Conectado");
            console.log(frame);
            suscripcionACancion(frame);
        },
        function(error){
            console.error("Error STOMP:", error);
        }
    );
}

function desconectar() {
    if (clienteCancion !== null) {
        clienteCancion.disconnect(() => {
            setConectado(false);
        });
        clienteCancion = null;
    }
}

function suscripcionACancion(frame) {
    const idCancion = document.getElementById('idCancion').value;

    clienteCancion.subscribe(`/cancion/${idCancion}/reacciones`, recibirReaccion);
    clienteCancion.subscribe(`/cancion/${idCancion}/pausa`, recibirPausa);
    clienteCancion.subscribe(`/cancion/${idCancion}/inicio`, recibirInicio);

    setConectado(true);
}

// === Funciones para recibir mensajes ===
function recibirReaccion(message) {
    const data = JSON.parse(message.body);
    const div = document.getElementById('divReacciones');
    const burbuja = document.createElement('div');
    burbuja.className = 'burbujaReaccion';
    burbuja.textContent = data.tipoReaccion;
    div.appendChild(burbuja);
    animarBurbuja(burbuja, 'arriba');
    setTimeout(() => burbuja.remove(), 3000);
}

function recibirPausa(message) {
    const data = JSON.parse(message.body);
    const div = document.getElementById('divPausa');
    const burbuja = document.createElement('div');
    burbuja.className = 'burbujaPausa';
    burbuja.textContent = data.nickname;
    div.appendChild(burbuja);
    animarBurbuja(burbuja, 'abajo');
    setTimeout(() => burbuja.remove(), 3000);
}

function recibirInicio(message) {
    const data = JSON.parse(message.body);
    const div = document.getElementById('divInicio');
    const burbuja = document.createElement('div');
    burbuja.className = 'burbujaInicio';
    burbuja.textContent = data.nickname;
    div.appendChild(burbuja);
    animarBurbuja(burbuja, 'arriba'); // corregido
    setTimeout(() => burbuja.remove(), 3000);
}

// === Funciones para enviar mensajes ===
function enviarReaccionServidor(tipoReaccion) {
    const nickname = document.getElementById('nicknameOrigen').value;
    const idCancion = document.getElementById('idCancion').value;

    if (clienteCancion && clienteCancion.connected) {
        const mensaje = { nickname, tipoReaccion, idCancion };
        clienteCancion.send("/apiCancion/enviarReaccion", {}, JSON.stringify(mensaje));
    } else {
        alert("No estás conectado.");
    }
}

function enviarPausaServidor(enPausa) {
    const nickname = document.getElementById('nicknameOrigen').value;
    const idCancion = document.getElementById('idCancion').value;

    if (clienteCancion && clienteCancion.connected) {
        const mensaje = { nickname, idCancion, enPausa };
        clienteCancion.send("/apiCancion/enviarPausa", {}, JSON.stringify(mensaje));
    } else {
        alert("No estás conectado.");
    }
}

function enviarInicioServidor() {
    const nickname = document.getElementById('nicknameOrigen').value;
    const idCancion = document.getElementById('idCancion').value;

    if (clienteCancion && clienteCancion.connected) {
        const mensaje = { nickname, idCancion };
        clienteCancion.send("/apiCancion/enviarInicio", {}, JSON.stringify(mensaje));
    } else {
        alert("No estás conectado.");
    }
}

// === Eventos automáticos desde el reproductor ===
function enviarEvento(evento) {
    const nickname = document.getElementById('nicknameOrigen').value;
    const idCancion = document.getElementById('idCancion').value;
    if (clienteCancion && clienteCancion.connected) {
        const mensaje = { nickname, idCancion, evento };
        clienteCancion.send("/apiCancion/enviarEvento", {}, JSON.stringify(mensaje));
    }
}
