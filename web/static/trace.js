(() => {
  const plane = document.querySelector("#plane");
  const trace = document.querySelector("#trace");
  const label = trace.querySelector("span");
  const cached = new WeakMap();
  let pointer = null;
  let frame = 0;

  // The plotter emits absolute M/L polylines, including separate M commands
  // at poles and between contour segments. Never trace across those gaps.
  function segments(path) {
    if (cached.has(path)) return cached.get(path);
    const lines = [];
    const vertices = /([ML])([-\d.e+]+) ([-\d.e+]+)/gi;
    let lastX, lastY;
    for (const [, command, x, y] of path.getAttribute("d").matchAll(vertices)) {
      const endX = Number(x), endY = Number(y);
      if (command === "L") lines.push([lastX, lastY, endX, endY]);
      lastX = endX;
      lastY = endY;
    }
    cached.set(path, lines);
    return lines;
  }

  function draw() {
    frame = 0;
    trace.hidden = true;
    if (!pointer || plane.classList.contains("dragging")) return;
    const graph = plane.querySelector(".graph");
    const target = document.elementFromPoint(pointer.x, pointer.y);
    if (!graph.contains(target) || target.closest(".intersection, .open-end")) return;
    const matrix = graph.getScreenCTM();
    const local = pointer.matrixTransform(matrix.inverse());
    const reach = 8 / matrix.a;
    let best = reach * reach;
    let hit;
    for (const path of graph.querySelectorAll(".curve")) {
      for (const [x, y, endX, endY] of segments(path)) {
        if (local.x < Math.min(x, endX) - reach || local.x > Math.max(x, endX) + reach ||
            local.y < Math.min(y, endY) - reach || local.y > Math.max(y, endY) + reach) continue;
        const dx = endX - x, dy = endY - y;
        const length2 = dx * dx + dy * dy;
        const t = length2 ? Math.max(0, Math.min(1, ((local.x-x)*dx + (local.y-y)*dy) / length2)) : 0;
        const px = x + t * dx, py = y + t * dy;
        const distance = (px-local.x)**2 + (py-local.y)**2;
        if (distance <= best) {
          best = distance;
          hit = { point: new DOMPoint(px, py), color: path.getAttribute("stroke") };
        }
      }
    }
    // Closed endpoints can be the entire graph (a singleton interval).
    for (const end of graph.querySelectorAll(".closed-end")) {
      const point = new DOMPoint(end.cx.baseVal.value, end.cy.baseVal.value);
      const distance = (point.x - local.x) ** 2 + (point.y - local.y) ** 2;
      if (distance <= best || end === target) {
        best = distance;
        hit = { point, color: end.getAttribute("stroke") };
        if (end === target) break;
      }
    }
    if (!hit) return;
    const scale = pixelsPerUnit(Number(graph.dataset.zoom));
    const x = (hit.point.x - Math.floor(graph.width.baseVal.value/2) + Number(graph.dataset.cx)) / scale;
    const y = (Math.floor(graph.height.baseVal.value/2) - Number(graph.dataset.cy) - hit.point.y) / scale;
    const screen = hit.point.matrixTransform(matrix);
    label.textContent = `(${Number(x.toPrecision(7))}, ${Number(y.toPrecision(7))})`;
    trace.style.left = `${screen.x}px`;
    trace.style.top = `${screen.y}px`;
    trace.style.setProperty("--trace-color", hit.color);
    trace.hidden = false;
    trace.classList.toggle("flip-x", screen.x + label.offsetWidth + 14 > window.innerWidth);
    trace.classList.toggle("flip-y", screen.y < label.offsetHeight + 14);
  }

  function schedule() {
    if (!frame) frame = requestAnimationFrame(draw);
  }
  function clear() {
    pointer = null;
    trace.hidden = true;
  }
  plane.addEventListener("pointermove", event => {
    if (event.buttons || event.pointerType === "touch") return clear();
    pointer = new DOMPoint(event.clientX, event.clientY);
    schedule();
  });
  plane.addEventListener("pointerleave", clear);
  plane.addEventListener("pointerdown", clear);
  plane.addEventListener("wheel", schedule, { passive: true });
  plane.addEventListener("htmx:afterSwap", schedule);
})();
