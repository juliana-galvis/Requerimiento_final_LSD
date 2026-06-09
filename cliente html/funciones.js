// funciones.js - streaming + reacciones unificado

// === MENU CORREGIDO Y BLINDADO ===
async function listarAudios() {
    const tipo = document.getElementById("tipo-audio").value;

    try {
        const response = await fetch(`http://localhost:5000/canciones/listar?tipo=${tipo}`);
        if (!response.ok) {
            throw new Error("Error al obtener lista de audios");
        }
        
        // CORRECCIÓN DE SEGURIDAD: Si el servidor devuelve null, usamos un arreglo vacío []
        const dataJson = await response.json();
        const audios = dataJson || [];

        window.audios = audios;

        const div = document.getElementById("lista-audios");
        div.innerHTML = "";
        
        // BLINDAJE: Si el arreglo está vacío, mostramos un mensaje amigable al cliente
        if (audios.length === 0) {
            div.innerHTML = `
                <div style="text-align: center; padding: 20px; color: #888; font-style: italic;">
                    No hay audios disponibles para la categoría "${tipo}".
                </div>
            `;
            // Ocultamos el panel de detalles lateral por si había quedado abierto con un audio previo
            const detalles = document.getElementById("detalles-audio");
            if (detalles) detalles.style.display = "none";
            return;
        }
        
        // Si hay datos, renderiza los botones de reproducción normalmente
        audios.forEach((audio, i) => {
            const btn = document.createElement("button");
            btn.innerHTML = `
                <span class="audio-titulo">${audio.titulo}</span>
                <span class="audio-duracion">${audio.duracion || '3:45'}</span>
            `;
            btn.style.display = "flex";
            btn.style.justifyContent = "space-between";
            btn.style.alignItems = "center";
            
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

    // CORRECCIÓN CRÍTICA: Forzamos a que se guarde el ID como un número entero puro
    document.getElementById("idCancion").value = parseInt(audio.id, 10);

    const meta = audio.metadatos || {};
    let htmlMetadatosEspecificos = "";

    switch (audio.tipoAudio) {
        case "Musica":
            htmlMetadatosEspecificos = `
                <strong>Artista Principal:</strong> ${meta.artistaPrincipal || audio.artista || 'Desconocido'}<br>
                <strong>Álbum:</strong> ${meta.album || 'Sencillo'}<br>
                <strong>Género Musical:</strong> ${meta.generoMusical || audio.genero || 'General'}<br>
            `;
            break;
        case "Podcast":
            htmlMetadatosEspecificos = `
                <strong>Programa (Podcast):</strong> ${meta.nombrePodcast || 'Serie'}<br>
                <strong>Episodio:</strong> ${meta.tituloEpisodio || audio.titulo}<br>
                <strong>Anfitrión (Host):</strong> ${meta.host || 'Desconocido'}<br>
            `;
            break;
        case "Audiolibro":
            htmlMetadatosEspecificos = `
                <strong>Título del Libro:</strong> ${meta.tituloLibro || audio.titulo}<br>
                <strong>Autor:</strong> ${meta.autor || 'Desconocido'}<br>
                <strong>Narrador:</strong> ${meta.narrador || 'Voz por defecto'}<br>
            `;
            break;
        case "RuidoBlanco":
            htmlMetadatosEspecificos = `
                <strong>Tipo de Sonido:</strong> ${meta.tipoSonido || 'Ruido Blanco'}<br>
                <strong>Fuente del Audio:</strong> ${meta.fuenteAudio || 'Sintético'}<br>
                <strong>Uso Sugerido:</strong> ${meta.usoSugerido || 'Relajación'}<br>
            `;
            break;
        default:
            htmlMetadatosEspecificos = `
                <strong>Artista/Autor:</strong> ${audio.artista || 'Desconocido'}<br>
                <strong>Categoría:</strong> ${audio.genero || 'General'}<br>
            `;
            break;
    }

    document.getElementById("info-audio").innerHTML = `
        <strong>Título General:</strong> ${audio.titulo}<br>
        <strong>Tipo de Contenido:</strong> <span style="color: #1db954; font-weight: bold;">${audio.tipoAudio || 'Música'}</span><br>
        ${htmlMetadatosEspecificos}
        <strong>Duración:</strong> ${audio.duracion || '3:45'}
    `;

    document.getElementById("detalles-audio").style.display = "block";
}

// === CONTROLES UNIFICADOS ===
function control_IniciarAudio() {
    if (!window.audioSeleccionado) {
        alert("Primero selecciona un audio.");
        return;
    }

    const audioId = window.audioSeleccionado.id;
    const formato = "mp3";

    if (typeof window.iniciar_streaming_cancion === 'function') {
        window.iniciar_streaming_cancion(audioId, formato);
        enviarInicioServidor();
    } else {
        console.error("No se encontró iniciar_streaming_cancion");
    }
}

function control_PausarAudio() {
    const audio = document.getElementById('audio-player');
    if (audio) {
        audio.pause();
        enviarPausaServidor(true);
    }
}

function control_ReanudarAudio() {
    const audio = document.getElementById('audio-player');
    if (audio) {
        audio.play();
        enviarPausaServidor(false);
    }
}


// === REACCIONES Y CONEXIÓN STOMP ===
let clienteCancion = null;

function setConectado(conectado) {
    document.getElementById('btnConectar').disabled = conectado;
    document.getElementById('btnDesconectar').disabled = !conectado;
    document.getElementById('nickname').disabled = conectado;

    const contador = document.getElementById('contador-oyentes');
    contador.style.display = conectado ? "inline-block" : "none";

    document.querySelectorAll('[data-control="reaccion"]').forEach(btn => btn.disabled = !conectado);
    document.querySelectorAll('[data-control="pausa"]').forEach(btn => btn.disabled = !conectado);
    document.querySelectorAll('[data-control="inicio"]').forEach(btn => btn.disabled = !conectado);
}

function conectar() {
    const nickname = document.getElementById('nickname').value.trim();
    const idCancion = document.getElementById('idCancion').value;

    if (!nickname) {
        alert("Por favor, ingresa tu Nickname antes de conectar.");
        return;
    }
    if (!idCancion) {
        alert("Selecciona una canción de la lista primero.");
        return;
    }

    console.log("Conectando a websocket...");
    const socket = new SockJS('http://localhost:9090/ws');
    clienteCancion = Stomp.over(socket);
    clienteCancion.debug = console.log;

    clienteCancion.connect(
        { nickname: nickname },
        function(frame){
            console.log("Conectado exitosamente");
            suscripcionACancion();
        },
        function(error){
            console.error("Error STOMP:", error);
        }
    );
}

// MEJORA: Detener streaming y audio local al desconectar
function desconectar() {
    if (clienteCancion !== null) {
        // 1. Detener por completo la reproducción multimedia en el cliente
        const audio = document.getElementById('audio-player');
        if (audio) {
            audio.pause();
            audio.src = ""; // Remueve el stream asignado liberando recursos
            audio.load();
        }

        // 2. Romper la conexión WebSocket
        clienteCancion.disconnect(() => {
            setConectado(false);
        });
        clienteCancion = null;
    }
}

function suscripcionACancion() {
    const idCancion = document.getElementById('idCancion').value;

    clienteCancion.subscribe(`/cancion/${idCancion}/reacciones`, recibirReaccion);
    clienteCancion.subscribe(`/cancion/${idCancion}/pausa`, recibirPausa);
    clienteCancion.subscribe(`/cancion/${idCancion}/inicio`, recibirInicio);
    
    // Cola opcional para el contador de oyentes en tiempo real
    clienteCancion.subscribe(`/cancion/${idCancion}/usuarios`, recibirContadorUsuarios);

    setConectado(true);
}

// === Funciones para recibir mensajes ===
function recibirContadorUsuarios(message) {
    try {
        const data = JSON.parse(message.body); 
        const contador = document.getElementById('contador-oyentes');
        
        // El servidor te debería enviar un JSON con la cantidad, por ejemplo: { "conectados": 3 }
        if (data && data.conectados !== undefined) {
            contador.textContent = `🟢 ${data.conectados} ${data.conectados === 1 ? 'oyente activo' : 'oyentes activos'}`;
        }
    } catch (error) {
        console.error("Error al procesar el contador de oyentes:", error);
    }
}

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
    burbuja.textContent = data.enPausa ? `⏸️ ${data.nickname}` : `▶️ ${data.nickname}`;
    div.appendChild(burbuja);
    
    const direccionAnimacion = data.enPausa ? 'abajo' : 'arriba';
    animarBurbuja(burbuja, direccionAnimacion);
    setTimeout(() => burbuja.remove(), 3000);
}

function recibirInicio(message) {
    const data = JSON.parse(message.body);
    const div = document.getElementById('divInicio');
    const burbuja = document.createElement('div');
    burbuja.className = 'burbujaInicio';
    burbuja.textContent = `🎶 ${data.nickname}`;
    div.appendChild(burbuja);
    animarBurbuja(burbuja, 'arriba');
    setTimeout(() => burbuja.remove(), 3000);
}

// === Funciones para enviar mensajes ===
function enviarReaccionServidor(tipoReaccion) {
    const nickname = document.getElementById('nickname').value;
    const idCancion = document.getElementById('idCancion').value;

    if (clienteCancion && clienteCancion.connected) {
        const mensaje = { nickname, tipoReaccion, idCancion };
        clienteCancion.send("/apiCancion/enviarReaccion", {}, JSON.stringify(mensaje));
    } else {
        alert("No estás conectado.");
    }
}

function enviarPausaServidor(enPausa) {
    const nickname = document.getElementById('nickname').value;
    const idCancion = document.getElementById('idCancion').value;

    if (clienteCancion && clienteCancion.connected) {
        const mensaje = { nickname, idCancion, enPausa };
        clienteCancion.send("/apiCancion/enviarPausa", {}, JSON.stringify(mensaje));
    }
}

function enviarInicioServidor() {
    const nickname = document.getElementById('nickname').value;
    const idCancion = document.getElementById('idCancion').value;

    if (clienteCancion && clienteCancion.connected) {
        const mensaje = { nickname, idCancion };
        clienteCancion.send("/apiCancion/enviarInicio", {}, JSON.stringify(mensaje));
    }
}