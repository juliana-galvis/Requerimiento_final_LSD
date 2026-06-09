function animarBurbuja(elemento, tipo) {

  elemento.style.opacity = 1;
  elemento.style.position = "absolute";

  if (tipo === "arriba") {

    elemento.animate([
      { transform: "translate(-50%,0)", opacity: 1 },
      { transform: "translate(-50%,-200px)", opacity: 0 }
    ], {
      duration: 2500,
      easing: "ease-out",
      fill: "forwards"
    });
  }

  if (tipo === "abajo") {

    elemento.animate([
      { transform: "translate(-50%,0)", opacity: 1 },
      { transform: "translate(-50%,120px)", opacity: 0 }
    ], {
      duration: 2500,
      easing: "ease-in",
      fill: "forwards"
    });
  }

  if (tipo === "s") {

    elemento.animate([
      { transform: "translate(-50%,0)", opacity: 1 },
      { transform: "translate(-20%,-60px)", opacity: .8 },
      { transform: "translate(-80%,-120px)", opacity: .5 },
      { transform: "translate(-50%,-200px)", opacity: 0 }
    ], {
      duration: 3000,
      easing: "ease-in-out",
      fill: "forwards"
    });
  }
}