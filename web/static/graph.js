const plane = document.querySelector("#plane");
const form = document.querySelector(".panel form");
let cx = Number(plane.querySelector(".graph").dataset.cx);
let cy = Number(plane.querySelector(".graph").dataset.cy);
let zoom = Number(plane.querySelector(".graph").dataset.zoom);
const zoomLimit = 10;
let zoomTimer;
let drag = null;
let frame = 0;

function requestPlot() {
  htmx.trigger(form, "viewportchange");
}

form.addEventListener("htmx:configRequest", event => {
  Object.assign(event.detail.parameters, {
    cx, cy, zoom, width: plane.clientWidth, height: plane.clientHeight
  });
});

function gridSpacing(level) {
  return Math.round(32 * 2 ** (level - Math.floor(level)));
}

function pixelsPerUnit(level) {
  return gridSpacing(level) * 2 ** Math.floor(level);
}

function positionGraph() {
  const graph = plane.querySelector(".graph");
  const originX = Math.floor(plane.clientWidth / 2) - cx;
  const originY = Math.floor(plane.clientHeight / 2) - cy;
  const grid = gridSpacing(zoom);
  plane.style.backgroundSize = `${grid}px ${grid}px`;
  plane.style.backgroundPosition = `${originX % grid}px ${originY % grid}px`;
  const ratio = pixelsPerUnit(zoom) / pixelsPerUnit(Number(graph.dataset.zoom));
  const dx = Number(graph.dataset.cx) * ratio - cx;
  const dy = Number(graph.dataset.cy) * ratio - cy;
  const width = Number(graph.getAttribute("width"));
  const height = Number(graph.getAttribute("height"));
  graph.style.left = `${Math.floor(plane.clientWidth / 2) - Math.floor(width / 2) * ratio + dx}px`;
  graph.style.top = `${Math.floor(plane.clientHeight / 2) - Math.floor(height / 2) * ratio + dy}px`;
  graph.style.transformOrigin = "0 0";
  graph.style.transform = `scale(${ratio})`;

  // Refresh halfway through the overscan, while the current SVG still covers the screen.
  return Math.abs(dx) * 4 > width - plane.clientWidth ||
         Math.abs(dy) * 4 > height - plane.clientHeight;
}

// The offsets are relative to the screen center, in CSS pixels. Keep the
// coordinate under that point stationary while changing pixels per math unit.
function changeZoom(direction, offsetX, offsetY) {
  const next = Math.max(-zoomLimit, Math.min(zoomLimit, zoom + direction / 8));
  if (drag || next === zoom) return;
  const ratio = pixelsPerUnit(next) / pixelsPerUnit(zoom);
  cx = Math.round((cx + offsetX) * ratio - offsetX);
  cy = Math.round((cy + offsetY) * ratio - offsetY);
  zoom = next;
  scheduleDraw();
  clearTimeout(zoomTimer);
  zoomTimer = setTimeout(requestPlot, 75);
}

let wheelDelta = 0;
let lastWheel = 0;
plane.addEventListener("wheel", event => {
  event.preventDefault();
  if (event.timeStamp - lastWheel > 200 || Math.sign(event.deltaY) !== Math.sign(wheelDelta)) {
    wheelDelta = 0;
  }
  lastWheel = event.timeStamp;
  const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? plane.clientHeight : 1;
  wheelDelta += event.deltaY * unit;
  if (Math.abs(wheelDelta) < 40) return;
  changeZoom(-Math.sign(wheelDelta), event.clientX - Math.floor(plane.clientWidth / 2),
    event.clientY - Math.floor(plane.clientHeight / 2));
  wheelDelta = 0;
}, { passive: false });

function scheduleDraw() {
  if (frame) return;
  frame = requestAnimationFrame(() => {
    frame = 0;
    if (positionGraph() && drag && !form.classList.contains("htmx-request")) {
      requestPlot();
    }
  });
}

// Position each response using the current center, even if the drag continued in flight.
plane.addEventListener("htmx:afterSwap", () => {
  positionGraph();
  scheduleDraw();
});

plane.addEventListener("pointerdown", event => {
  if (drag || event.button !== 0) return;
  plane.setPointerCapture(event.pointerId);
  drag = { id: event.pointerId, x: event.clientX, y: event.clientY, cx, cy };
  plane.classList.add("dragging");
});

plane.addEventListener("pointermove", event => {
  if (!drag || drag.id !== event.pointerId) return;
  cx = Math.round(drag.cx + drag.x - event.clientX);
  cy = Math.round(drag.cy + drag.y - event.clientY);
  scheduleDraw();
});

plane.addEventListener("lostpointercapture", event => {
  if (!drag || drag.id !== event.pointerId) return;
  const moved = cx !== drag.cx || cy !== drag.cy;
  drag = null;
  plane.classList.remove("dragging");
  if (moved) requestPlot();
});

new ResizeObserver(() => {
  positionGraph();
  requestPlot();
}).observe(plane);

const themeButton = document.querySelector("#theme");
const systemDark = matchMedia("(prefers-color-scheme: dark)");
let theme;
try { theme = localStorage.getItem("nplot-theme"); } catch { /* Storage may be unavailable. */ }
function applyTheme() {
  const dark = theme === "dark" || (theme !== "light" && systemDark.matches);
  document.documentElement.style.colorScheme = dark ? "dark" : "light";
  themeButton.setAttribute("aria-pressed", String(dark));
}
themeButton.addEventListener("click", () => {
  theme = themeButton.getAttribute("aria-pressed") === "true" ? "light" : "dark";
  applyTheme();
  try { localStorage.setItem("nplot-theme", theme); } catch { /* Keep the choice for this page. */ }
});
systemDark.addEventListener("change", applyTheme);
applyTheme();
