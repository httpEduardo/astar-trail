"use strict";
const output = document.getElementById("output");
const solveButton = document.getElementById("solveButton");
function parsePair(text) {
    return text.split(",").map((v) => parseInt(v.trim(), 10));
}
solveButton.addEventListener("click", () => {
    const grid = document.getElementById("gridInput").value;
    const start = parsePair(document.getElementById("startInput").value);
    const end = parsePair(document.getElementById("endInput").value);
    fetch("/api/path", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ grid, start, end }),
    })
        .then((res) => res.json())
        .then((data) => {
        output.textContent = JSON.stringify(data, null, 2);
    });
});
