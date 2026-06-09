const BASE_URL = "http://localhost:5000";

// Cambiar la vista del formulario según el tipo seleccionado
function cambiarCamposDinamicos() {
    const tipo = document.getElementById("tipo-audio").value;
    
    // Ocultar todos los bloques dinámicos
    document.querySelectorAll(".campos-dinamicos").forEach(div => {
        div.style.display = "none";
        // Quitar el "required" de los inputs ocultos para que dejen enviar el formulario
        div.querySelectorAll("input").forEach(input => input.required = false);
    });

    // Mostrar el bloque seleccionado y volver obligatorios sus campos
    if (tipo === "Musica") {
        document.getElementById("campos-musica").style.display = "block";
        document.getElementById("musica-artista").required = true;
        document.getElementById("musica-genero").required = true;
    } else if (tipo === "Podcast") {
        document.getElementById("campos-podcast").style.display = "block";
        document.getElementById("podcast-nombre").required = true;
        document.getElementById("podcast-episodio").required = true;
    } else if (tipo === "Audiolibro") {
        document.getElementById("campos-audiolibro").style.display = "block";
        document.getElementById("libro-titulo").required = true;
        document.getElementById("libro-autor").required = true;
    } else if (tipo === "RuidoBlanco") {
        document.getElementById("campos-ruidoblanco").style.display = "block";
        document.getElementById("ruido-tipo").required = true;
        document.getElementById("ruido-fuente").required = true;
    }
}

// Registrar un nuevo audio de manera dinámica
document.getElementById("form-audio").addEventListener("submit", async (e) => {
    e.preventDefault();

    const titulo = document.getElementById("titulo").value;
    const tipoAudio = document.getElementById("tipo-audio").value;
    const archivo = document.getElementById("archivo").files[0];

    const formData = new FormData();
    formData.append("titulo", titulo);
    formData.append("tipoAudio", tipoAudio); // Enviamos el tipo al servidor
    if (archivo) {
        formData.append("file", archivo);
    }

    // Inyectar metadatos específicos según el tipo de audio elegido
    if (tipoAudio === "Musica") {
        formData.append("artistaPrincipal", document.getElementById("musica-artista").value);
        formData.append("album", document.getElementById("musica-album").value);
        formData.append("generoMusical", document.getElementById("musica-genero").value);
    } else if (tipoAudio === "Podcast") {
        formData.append("nombrePodcast", document.getElementById("podcast-nombre").value);
        formData.append("tituloEpisodio", document.getElementById("podcast-episodio").value);
        formData.append("host", document.getElementById("podcast-host").value);
    } else if (tipoAudio === "Audiolibro") {
        formData.append("tituloLibro", document.getElementById("libro-titulo").value);
        formData.append("autor", document.getElementById("libro-autor").value);
        formData.append("narrador", document.getElementById("libro-narrador").value);
    } else if (tipoAudio === "RuidoBlanco") {
        formData.append("tipoSonido", document.getElementById("ruido-tipo").value);
        formData.append("fuenteAudio", document.getElementById("ruido-fuente").value);
        formData.append("usoSugerido", document.getElementById("ruido-uso").value);
    }

    try {
        const response = await fetch(`${BASE_URL}/canciones/almacenamiento`, {
            method: "POST",
            body: formData
        });
        const data = await response.json();
        alert("Audio registrado con éxito en el sistema!");
        document.getElementById("form-audio").reset();
        cambiarCamposDinamicos();
    } catch (error) {
        alert("Error al registrar el audio en el servidor: " + error);
    }
});

// Listar audios interactivos (Mantiene tus botones perfectos)
async function listarAudios() {
    try {
        const response = await fetch(`${BASE_URL}/canciones/listar`);
        const data = await response.json();
        const div = document.getElementById("lista-audios");
        
        window.audiosAdmin = data || [];

        if (window.audiosAdmin.length === 0) {
            div.innerHTML = "<p style='color: #888; font-style: italic;'>No hay ningún audio registrado en el sistema.</p>";
            document.getElementById("detalles-audio-admin").style.display = "none";
            return;
        }
        
        div.innerHTML = "";
        const ul = document.createElement("ul");

        window.audiosAdmin.forEach((a, i) => {
            const li = document.createElement("li");
            
            li.style.display = "flex";
            li.style.justifyContent = "space-between";
            li.style.alignItems = "center";
            li.style.cursor = "pointer";
            
            const tipoReal = a.tipoAudio || "Música"; 
            li.innerHTML = `
                <span><b style="color: #1db954;">[${tipoReal}]</b> ${a.titulo}</span>
                <span class="ver-mas-link" style="color: #b3b3b3; font-size: 0.85em; transition: color 0.2s;">Ver detalles →</span>
            `;
            
            li.onmouseover = () => {
                li.style.backgroundColor = "#2f2f2f";
                li.style.borderColor = "#444";
                li.querySelector(".ver-mas-link").style.color = "#1db954";
            };
            li.onmouseout = () => {
                li.style.backgroundColor = "#252525";
                li.style.borderColor = "#2e2e2e";
                li.querySelector(".ver-mas-link").style.color = "#b3b3b3";
            };
            
            li.onclick = () => verDetallesAdmin(i);
            ul.appendChild(li);
        });

        div.appendChild(ul);
    } catch (error) {
        alert("Error al listar audios: " + error);
    }
}

// Listar géneros corregido contra nulos (BBDD Vacía)
async function listarGeneros() {
    try {
        const response = await fetch(`${BASE_URL}/canciones/generos`);
        const data = await response.json();
        const div = document.getElementById("lista-generos");
        
        const generosSeguros = data || [];

        if (generosSeguros.length === 0) {
            div.innerHTML = "<p style='color: #888; font-style: italic;'>No hay categorías o géneros disponibles.</p>";
            return;
        }

        div.innerHTML = "<ul>" + generosSeguros.map(g => `<li>${g}</li>`).join("") + "</ul>";
    } catch (error) {
        alert("Error al listar géneros: " + error);
    }
}

function verDetallesAdmin(idx) {
    const audio = window.audiosAdmin[idx];
    const meta = audio.metadatos || {};
    let htmlMetadatosEspecificos = "";

    switch (audio.tipoAudio) {
        case "Musica":
            htmlMetadatosEspecificos = `
                <p><span style="color: #b3b3b3; font-weight: 600;">Artista Principal:</span> <span style="color: white;">${meta.artistaPrincipal || audio.artista || 'Desconocido'}</span></p>
                <p><span style="color: #b3b3b3; font-weight: 600;">Álbum:</span> <span style="color: white;">${meta.album || 'Sencillo'}</span></p>
                <p><span style="color: #b3b3b3; font-weight: 600;">Género Musical:</span> <span style="color: white;">${meta.generoMusical || audio.genero || 'General'}</span></p>
            `;
            break;
        case "Podcast":
            htmlMetadatosEspecificos = `
                <p><span style="color: #b3b3b3; font-weight: 600;">Programa (Podcast):</span> <span style="color: white;">${meta.nombrePodcast || 'Serie'}</span></p>
                <p><span style="color: #b3b3b3; font-weight: 600;">Episodio:</span> <span style="color: white;">${meta.tituloEpisodio || audio.titulo}</span></p>
                <p><span style="color: #b3b3b3; font-weight: 600;">Anfitrión (Host):</span> <span style="color: white;">${meta.host || 'Desconocido'}</span></p>
            `;
            break;
        case "Audiolibro":
            htmlMetadatosEspecificos = `
                <p><span style="color: #b3b3b3; font-weight: 600;">Título del Libro:</span> <span style="color: white;">${meta.tituloLibro || audio.titulo}</span></p>
                <p><span style="color: #b3b3b3; font-weight: 600;">Autor:</span> <span style="color: white;">${meta.autor || 'Desconocido'}</span></p>
                <p><span style="color: #b3b3b3; font-weight: 600;">Narrador:</span> <span style="color: white;">${meta.narrador || 'Voz por defecto'}</span></p>
            `;
            break;
        case "RuidoBlanco":
            htmlMetadatosEspecificos = `
                <p><span style="color: #b3b3b3; font-weight: 600;">Tipo de Sonido:</span> <span style="color: white;">${meta.tipoSonido || 'Ruido Blanco'}</span></p>
                <p><span style="color: #b3b3b3; font-weight: 600;">Fuente del Audio:</span> <span style="color: white;">${meta.fuenteAudio || 'Sintético'}</span></p>
                <p><span style="color: #b3b3b3; font-weight: 600;">Uso Sugerido:</span> <span style="color: white;">${meta.usoSugerido || 'Relajación'}</span></p>
            `;
            break;
    }

    // Estructura homogénea con interlineado espaciado y limpio
    document.getElementById("info-audio-admin").innerHTML = `
        <div style="display: flex; flex-direction: column; gap: 8px; font-size: 14px; line-height: 1.6;">
            <p><span style="color: #b3b3b3; font-weight: 600;">ID del Sistema:</span> <span style="color: white;">${audio.id}</span></p>
            <p><span style="color: #b3b3b3; font-weight: 600;">Título General:</span> <span style="color: white;">${audio.titulo}</span></p>
            <p><span style="color: #b3b3b3; font-weight: 600;">Tipo de Contenido:</span> <span style="color: #1db954; font-weight: bold;">${audio.tipoAudio || 'Música'}</span></p>
            <p><span style="color: #b3b3b3; font-weight: 600;">Duración:</span> <span style="color: white;">${audio.duracion || '3:45'}</span></p>
            ${htmlMetadatosEspecificos}
        </div>
    `;

    document.getElementById("detalles-audio-admin").style.display = "block";
}