document.getElementById("fullscreen-overlay").addEventListener("touchstart", closeFullscreen);

function openFullscreen(img) {
    document.getElementById("fullscreen-image").src = img.src;
    document.getElementById("fullscreen-overlay").style.display = "flex";
}

function closeFullscreen() {
    document.getElementById("fullscreen-overlay").style.display = "none";
}