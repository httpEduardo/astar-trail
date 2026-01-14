const output = document.getElementById("output") as HTMLPreElement;
const solveButton = document.getElementById("solveButton") as HTMLButtonElement;

function parsePair(text: string): number[] {
  return text.split(",").map((v) => parseInt(v.trim(), 10));
}

solveButton.addEventListener("click", () => {
  const grid = (document.getElementById("gridInput") as HTMLTextAreaElement).value;
  const start = parsePair((document.getElementById("startInput") as HTMLInputElement).value);
  const end = parsePair((document.getElementById("endInput") as HTMLInputElement).value);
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
