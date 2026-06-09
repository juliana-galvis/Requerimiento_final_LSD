const BASE_URL = "http://localhost:5000";

// Registrar un nuevo audio
document.getElementById("form-audio").addEventListener("submit", async (e) => {
    e.preventDefault();

    const titulo = document.getElementById("titulo").value;
    const artista = document.getElementById("artista").value;
    const genero = document.getElementById("genero").value;
    const archivo = document.getElementById("archivo").files[0];

    const formData = new FormData();
    formData.append("titulo", titulo);
    formData.append("artista", artista);
    formData.append("genero", genero);
    if (archivo) {
        formData.append("file", archivo);
    }

    try {
        const response = await fetch(`${BASE_URL}/canciones/almacenamiento`, {
            method: "POST",
            body: formData
        });
        const data = await response.json();
        alert("✅ Audio registrado: " + JSON.stringify(data));
    } catch (error) {
        alert("❌ Error al registrar audio: " + error);
    }
});

// Listar audios
async function listarAudios() {
    try {
        const response = await fetch(`${BASE_URL}/canciones/listar`);
        const data = await response.json();
        const div = document.getElementById("lista-audios");
        div.innerHTML = "<ul>" + data.map(a => `<li>${a.titulo} - ${a.artista} (${a.genero})</li>`).join("") + "</ul>";
    } catch (error) {
        alert("❌ Error al listar audios: " + error);
    }
}

// Listar géneros
async function listarGeneros() {
    try {
        const response = await fetch(`${BASE_URL}/canciones/generos`);
        const data = await response.json();
        const div = document.getElementById("lista-generos");
        div.innerHTML = "<ul>" + data.map(g => `<li>${g}</li>`).join("") + "</ul>";
    } catch (error) {
        alert("❌ Error al listar géneros: " + error);
    }
}
