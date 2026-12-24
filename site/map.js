// A small simulation of how GoDownload splits, resumes and repairs a file.
const BLOCKS = 384;
const RATE = 3.4; // blocks a second for one connection
const EMPTY = 0, DONE = 1, BAD = 2;

const $ = id => document.getElementById(id);
const canvas = $('map'), ctx = canvas.getContext('2d');
const slider = $('map-connections'), toggle = $('map-toggle'), damage = $('map-damage');
const note = $('map-note'), percent = $('map-percent'), count = $('map-count');

let state, owner, queue, workers, running, visible = false, frame = 0, last = 0, cols = 48, size = 0, repairing = 0;

const colour = i => `hsl(${(252 - (i * 67) % 74)} 82% ${62 + (i % 3) * 5}%)`;
const total = () => state.reduce((sum, s) => sum + (s === DONE), 0);
const say = text => { if (note.textContent !== text) note.textContent = text; };

function reset() {
  state = new Uint8Array(BLOCKS);
  owner = new Uint8Array(BLOCKS);
  const n = +slider.value;
  repairing = 0;
  workers = [];
  queue = Array.from({ length: n }, (_, i) =>
    ({ next: Math.round(i * BLOCKS / n), end: Math.round((i + 1) * BLOCKS / n) }));
  resizeWorkers();
}

function resizeWorkers() {
  const n = +slider.value;
  // A removed connection hands its unfinished part back.
  for (const { part } of workers.splice(n)) if (part) queue.push(part);
  while (workers.length < n) workers.push({ part: null, progress: 0, pace: .7 + Math.random() * .6 });
  count.textContent = n + (n === 1 ? ' connection' : ' connections');
}

// Waiting parts go first; otherwise take half of the largest part still left.
function nextPart() {
  if (queue.length) return queue.shift();
  let largest = null, left = 1;
  for (const { part } of workers) {
    if (part && part.end - part.next > left) { largest = part; left = part.end - part.next; }
  }
  if (!largest) return null;
  const middle = largest.end - Math.floor(left / 2);
  const part = { next: middle, end: largest.end };
  largest.end = middle;
  return part;
}

function step(seconds) {
  const each = RATE * workers.length ** -.12; // shared bandwidth
  workers.forEach((worker, i) => {
    if (!worker.part) { worker.part = nextPart(); worker.progress = 0; }
    if (!worker.part) return;
    worker.progress += each * worker.pace * seconds;
    while (worker.part && worker.progress >= 1) {
      worker.progress--;
      state[worker.part.next] = DONE;
      owner[worker.part.next] = i;
      if (++worker.part.next >= worker.part.end) worker.part = null;
    }
  });
  if (total() === BLOCKS) {
    running = false;
    say(repairing ? `Repaired. ${repairing} blocks were fetched again and the other ${BLOCKS - repairing} stayed put.` :
      'Complete. Damage a few blocks to see a repair.');
    repairing = 0;
    label();
  }
}

function box(x, y, w, h, fill) {
  ctx.fillStyle = fill;
  ctx.fillRect(x, y, w, h);
}

function draw() {
  const cell = size / cols, gap = Math.max(2, cell * .14), side = cell - gap;
  const complete = total() === BLOCKS;
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  for (let b = 0; b < BLOCKS; b++) {
    box((b % cols) * cell, Math.floor(b / cols) * cell, side, side,
      state[b] === BAD ? '#f87171' : state[b] === EMPTY ? '#262b3b' : complete ? '#5eead4' : colour(owner[b]));
  }
  for (const { part, progress } of workers) {
    if (!part) continue;
    box((part.next % cols) * cell, Math.floor(part.next / cols) * cell, side * Math.min(1, .25 + progress * .75), side, '#5eead4');
  }
  percent.textContent = Math.floor(total() / BLOCKS * 100) + '%';
}

function tick(now) {
  frame = 0;
  step(Math.min(.1, (now - last) / 1000));
  last = now;
  draw();
  play();
}

function play() {
  if (!running || !visible || frame) return;
  frame = requestAnimationFrame(tick);
}

function label() {
  const complete = total() === BLOCKS;
  toggle.textContent = running ? 'Pause' : complete ? 'Download again' : total() ? 'Resume' : 'Start';
  damage.disabled = !total();
}

function start() {
  running = true;
  last = performance.now();
  label();
  play();
}

toggle.addEventListener('click', () => {
  if (running) {
    running = false;
    say(`Paused at ${percent.textContent}. Quit, crash or reboot, and it continues from here.`);
    label();
    return;
  }
  if (total() === BLOCKS) reset();
  say('Each colour is a connection working on its own part of the file.');
  start();
});

damage.addEventListener('click', () => {
  const done = [...state.keys()].filter(b => state[b] === DONE);
  const wanted = Math.min(14, done.length);
  for (let i = 0; i < wanted; i++) {
    const [b] = done.splice(Math.floor(Math.random() * done.length), 1);
    state[b] = BAD;
    queue.push({ next: b, end: b + 1 });
  }
  repairing += wanted;
  draw();
  say(`${wanted} blocks failed their checksum. Only those are fetched again.`);
  running = false;
  label();
  // Leave the damage on screen for a moment before the repair starts.
  toggle.disabled = damage.disabled = true;
  setTimeout(() => { toggle.disabled = false; start(); }, 900);
});

slider.addEventListener('input', () => { resizeWorkers(); draw(); });

new ResizeObserver(([entry]) => {
  const width = entry.contentRect.width;
  if (!width) return;
  cols = width > 760 ? 48 : width > 440 ? 32 : 24;
  canvas.style.setProperty('--cols', cols);
  canvas.style.setProperty('--rows', BLOCKS / cols);
  size = canvas.width = Math.round(width * Math.min(2, devicePixelRatio));
  canvas.height = Math.round(size * (BLOCKS / cols) / cols);
  draw();
}).observe(canvas);

new IntersectionObserver(([entry]) => {
  visible = entry.isIntersecting;
  last = performance.now();
  play();
}).observe(canvas);

reset();
$('map-controls').hidden = false;
if (matchMedia('(prefers-reduced-motion: reduce)').matches) label();
else start();
