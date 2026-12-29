// Local design preview. Only the selection changes, never the sample maps.
const updateTools = (() => {
  const find = id => document.getElementById(id);
  const tools = find("tools"), toggle = find("toggle"), panel = find("selection");
  const rail = [...find("rail").children], layers = [...find("layers").children];
  const labels = layers.map(button => button.textContent);
  const canvas = find("cells"), ctx = canvas.getContext("2d");
  const anchors = [
    [[4, 14], [8, 9], [25, 9]], // Spawn, food and oxygen in the three planet plans.
    [[4, 20], [27, 18], [7, 7]],
    [[4, 14], [27, 8], [15, 18]]
  ];
  let planet, size, mode = 0, selecting = false, box = true;
  let targets = new Set([mode]), cells = new Set(), drag;

  function solid(x, y) {
    if (y < 4) return false;
    if (x === 0 || x === 31 || y === 4 || y === 23) return true;
    const hatch = anchors[planet][0][1];
    if (x >= 3 && x <= 5 && y >= hatch - 3 && y < hatch) return true;
    if (planet === 0) return x === 15 && y <= 18 && y !== 9;
    if (planet === 1) return y >= 12 && y <= 14 && x !== 7 && x !== 24;
    return (x === 10 && y !== 8 && y !== 18) || (x === 21 && y !== 10 && y !== 20) ||
           (y === 14 && x >= 11 && x <= 17);
  }

  function draw() {
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.lineWidth = 1;
    let solids = 0, placements = 0;
    if (targets.has(1)) {
      ctx.fillStyle = "#ff483a44";
      ctx.strokeStyle = "#ff735aaa";
      ctx.beginPath();
      for (let y = 4; y < 24; y++) {
        for (let x = 0; x < 32; x++) {
          if (!solid(x, y)) continue;
          if (cells.has(32 * y + x)) solids++;
          ctx.fillRect(16 * x, 16 * y, 16, 16);
          ctx.moveTo(16 * x, 16 * y + 16);
          ctx.lineTo(16 * x + 16, 16 * y);
        }
      }
      ctx.stroke();
    }
    if (targets.has(2)) {
      ctx.font = "bold 13px Arial";
      ctx.textAlign = "center";
      anchors[planet].forEach(([x, y], i) => {
        const chosen = cells.has(32 * y + x);
        if (chosen) placements++;
        ctx.fillStyle = chosen ? "white" : ["#8ef4bd", "#ffce56", "#75dbff"][i];
        ctx.fillRect(16 * x, 16 * y, 16, 16);
        ctx.fillStyle = "#121720";
        ctx.fillText("SFO"[i], 16 * x + 8, 16 * y + 13);
      });
    }
    if (!selecting) return;
    ctx.fillStyle = "#80cfff44";
    ctx.strokeStyle = "#c5ecff";
    ctx.lineWidth = size === 848 ? 2 : 1;
    ctx.beginPath();
    for (const cell of cells) {
      const x = cell % 32 * 16, y = Math.floor(cell / 32) * 16;
      ctx.fillRect(x, y, 16, 16);
      // Stroke only exposed edges so Shift-added boxes form a single outline.
      if (!cells.has(cell - 32)) { ctx.moveTo(x, y + .5); ctx.lineTo(x + 16, y + .5); }
      if (!cells.has(cell + 32)) { ctx.moveTo(x, y + 15.5); ctx.lineTo(x + 16, y + 15.5); }
      if (!x || !cells.has(cell - 1)) { ctx.moveTo(x + .5, y); ctx.lineTo(x + .5, y + 16); }
      if (x === 496 || !cells.has(cell + 1)) { ctx.moveTo(x + 15.5, y); ctx.lineTo(x + 15.5, y + 16); }
    }
    ctx.stroke();
    const counts = [];
    if (targets.has(0) || targets.has(1)) counts.push(cells.size + (cells.size === 1 ? " cell" : " cells"));
    if (targets.has(1)) counts.push(solids + " solid");
    if (targets.has(2)) counts.push(placements + (placements === 1 ? " placement" : " placements"));
    find("summary").textContent = counts.join("  ·  ");
  }

  function refresh() {
    tools.classList.toggle("painting", !selecting && mode === 0);
    tools.classList.toggle("selecting", selecting);
    const capture = ["", "env", "entities"][mode];
    tools.style.setProperty("--capture", capture ? 'url("images/selection/' + capture + '-' + size + '.png")' : "none");
    rail.forEach((button, i) => button.setAttribute("aria-pressed", mode === i));
    const hint = (selecting ? "Exit Select" : ["Select artwork", "Select environment cells", "Select placements"][mode]) + " (Shift+M)";
    toggle.setAttribute("aria-label", hint);
    toggle.title = hint;
    toggle.setAttribute("aria-pressed", selecting);
    panel.hidden = !selecting;
    find("tool-status").hidden = !selecting && mode === 0;
    find("tool-status").textContent = selecting
      ? (targets.has(2) ? "S Spawn   ·   F Food   ·   O Oxygen" : "Shift adds cells   ·   Esc clears or exits")
      : ["Base", "Solid", "Spawn"][mode];
    find("scope").textContent = "Selection · " + (targets.size > 1 ? targets.size + " layers" : ["Visual (Base)", "Environment", "Entities"][mode]);
    layers.forEach((button, i) => {
      button.setAttribute("aria-pressed", targets.has(i));
      button.setAttribute("aria-disabled", i === mode);
      button.title = i === mode ? "Active layer · change it on the left" :
        (targets.has(i) ? "Exclude " : "Include ") + labels[i];
    });
    find("box").setAttribute("aria-pressed", box);
    find("cell").setAttribute("aria-pressed", !box);
    find("tiles").hidden = !targets.has(0);
    draw();
  }

  function reset() {
    drag = null;
    cells.clear();
    targets = new Set([mode]);
    panel.scrollTop = 0;
    refresh();
  }

  toggle.onclick = () => {
    if (drag) return;
    selecting = !selecting;
    reset();
  };
  rail.forEach((button, i) => button.onclick = () => {
    if (drag || i === mode) return;
    mode = i;
    reset();
  });
  layers.forEach((button, i) => button.onclick = () => {
    if (drag || i === mode) return;
    if (!targets.delete(i)) targets.add(i);
    refresh();
  });
  find("box").onclick = () => { box = true; refresh(); };
  find("cell").onclick = () => { box = false; refresh(); };
  find("all").onclick = () => { cells = new Set(Array.from({ length: 32 * 24 }, (_, i) => i)); draw(); };
  find("clear").onclick = () => { cells.clear(); draw(); };

  function point(event) {
    const bounds = canvas.getBoundingClientRect();
    const index = (pos, count) => Math.min(count - 1, Math.max(0, Math.floor(pos * count)));
    return [index((event.clientX - bounds.left) / bounds.width, 32),
            index((event.clientY - bounds.top) / bounds.height, 24)];
  }

  function extend(event) {
    if (!drag || drag.id !== event.pointerId) return;
    const [x, y] = drag.start, [endX, endY] = box ? point(event) : drag.start;
    cells = new Set(drag.add ? drag.before : []);
    for (let row = Math.min(y, endY); row <= Math.max(y, endY); row++) {
      for (let col = Math.min(x, endX); col <= Math.max(x, endX); col++) cells.add(32 * row + col);
    }
    draw();
  }

  canvas.onpointerdown = event => {
    if (event.button !== 0 || drag || !selecting) return;
    canvas.setPointerCapture(event.pointerId);
    drag = { id: event.pointerId, start: point(event), before: cells, add: event.shiftKey };
    extend(event);
  };
  canvas.onpointermove = extend;
  canvas.onpointerup = event => {
    if (drag?.id !== event.pointerId) return;
    extend(event);
    drag = null;
  };
  function cancelDrag() {
    if (!drag) return;
    cells = drag.before;
    drag = null;
    draw();
  }
  canvas.onlostpointercapture = cancelDrag;
  canvas.oncontextmenu = event => {
    event.preventDefault();
    if (drag) cancelDrag();
    else find("clear").click();
  };
  document.addEventListener("keydown", event => {
    if (tools.hidden || event.repeat || event.ctrlKey || event.altKey || event.metaKey) return;
    if (event.shiftKey && event.key.toLowerCase() === "m") toggle.click();
    if (selecting && event.key === "Escape") {
      if (drag) cancelDrag();
      else if (cells.size) find("clear").click();
      else toggle.click();
    }
  });

  return (proposed, width, map, single) => {
    tools.hidden = !proposed;
    tools.classList.toggle("compact", width === 848);
    tools.classList.toggle("single", single);
    size = width;
    if (planet === map && proposed) return refresh();
    planet = map;
    reset();
  };
})();
