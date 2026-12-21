const select = (s) => document.querySelector(s);
let historyPoints = Array.from({ length: 151 }, (_, i) =>
  Math.max(
    1,
    Math.min(i / 32, 1) *
      (22 + 4 * Math.sin(i / 7) + 2 * Math.sin(i / 3) + Math.cos(i * 4) * 2),
  ),
);
let progress = 46,
  tick = 0,
  running = !matchMedia("(prefers-reduced-motion: reduce)").matches;
function draw() {
  const points = historyPoints
    .map((speed, i) => [(i * 1000) / 150, 175 - speed * 5].join(","))
    .join(" ");
  select("polyline").setAttribute("points", points);
  select("polygon").setAttribute("points", "0,175 " + points + " 1000,175");
  select("output").textContent = running
    ? historyPoints.at(-1).toFixed(1)
    : "0.0";
  select("progress").value = progress;
  select(".transfer strong").textContent = Math.floor(progress) + "%";
  select("button").textContent = running
    ? "Ⅱ  Pause"
    : progress >= 100
      ? "↻ Replay"
      : "▷ Resume";
}
select("button").onclick = () => {
  if (progress >= 100) progress = 0;
  running = !running;
  draw();
};
draw();
setInterval(() => {
  if (!running || document.hidden) return;
  tick++;
  const rate = 23 + 4 * Math.sin(tick / 7) + 5 * (Math.random() - 0.5);
  historyPoints.shift();
  historyPoints.push(rate);
  progress = Math.min(100, progress + rate / 150);
  if (progress >= 100) running = false;
  draw();
}, 400);
