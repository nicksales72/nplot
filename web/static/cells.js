(() => {
  const cells = document.querySelector("#cells");
  const add = document.querySelector("#add-cell");
  const symbols = new Map([
    ["\\mathbb{R}", "ℝ"], ["->", "→"], ["pi", "π"], ["\\infty", "∞"],
    ["*", "·"], ["-", "−"]
  ]);

  // Typeset the calculator's input syntax without changing what Go evaluates.
  // MathML uses the browser's math font and needs no remote fonts or scripts.
  function mathNode(tag, ...children) {
    const node = document.createElementNS("http://www.w3.org/1998/Math/MathML", tag);
    node.append(...children);
    return node;
  }

  function notation(source) {
    const tokens = source.match(/\\mathbb\{R\}|\\infty|\\int|->|(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?|[a-z]+|[^\s]/gi) || [];
    let i = 0;

    function atom() {
      const token = tokens[i++];
      if (["int", "\\int", "∫"].includes(token) && tokens[i] === "_") {
        i++;
        const limit = () => {
          const row = mathNode("mrow");
          if (tokens[i] !== "{") return row;
          i++;
          while (i < tokens.length && tokens[i] !== "}") row.append(power());
          if (tokens[i] === "}") i++;
          return row;
        };
        const lower = limit();
        if (tokens[i] === "^") i++;
        return mathNode("msubsup", mathNode("mo", "∫"), lower, limit());
      }
      if (/^d[a-z]+$/i.test(token) && tokens[i] === "/" && /^d[a-z]+$/i.test(tokens[i + 1] ?? "")) {
        const variable = tokens[i + 1].slice(1);
        i += 2;
        const differential = name => mathNode("mrow", mathNode("mi", "d"), mathNode("mi", name));
        return mathNode("mfrac", differential(token.slice(1)), differential(variable));
      }
      if (token === "(") {
        const group = mathNode("mrow", mathNode("mo", "("));
        while (i < tokens.length && tokens[i] !== ")") group.append(power());
        if (tokens[i] === ")") group.append(mathNode("mo", tokens[i++]));
        return group;
      }
      const text = symbols.get(token) ?? token;
      if (/^[\d.]/.test(token)) return mathNode("mn", text);
      if (/^[a-zℝπ∞]/i.test(text)) {
        let name = mathNode("mi", text);
        let primes = "";
        while (["'", "′", "’"].includes(tokens[i])) {
          primes += "′";
          i++;
        }
        if (primes) name = mathNode("msup", name, mathNode("mo", primes));
        return tokens[i] === "(" ? mathNode("mrow", name, atom()) : name;
      }
      return mathNode("mo", text);
    }

    function power() {
      const base = atom();
      if (tokens[i] !== "^" || i + 1 >= tokens.length) return base;
      i++;
      const sign = ["+", "-"].includes(tokens[i]) && i + 1 < tokens.length ? atom() : null;
      const exponent = power();
      return mathNode("msup", base, sign ? mathNode("mrow", sign, exponent) : exponent);
    }

    const math = mathNode("math");
    while (i < tokens.length) math.append(power());
    return math;
  }

  function renderField(input) {
    const preview = input.nextElementSibling;
    preview.replaceChildren();
    if (input.value.trim()) preview.append(notation(input.value));
    if (input.name === "binding") {
      const signature = /^\s*([a-z]+)\s*\(\s*([a-z]+)\s*\)\s*=/i.exec(input.value);
      const cell = input.closest(".cell");
      cell.querySelector("[name=declaration]").placeholder = `${signature?.[1] ?? "f"} : ℝ → ℝ`;
      const limits = /(?:^|=)\s*(?:\\?int|∫)\s*_\s*\{([^{}]*)\}\s*\^\s*\{([^{}]*)\}/i.exec(input.value);
      cell.querySelector(".area-options").hidden = !limits;
      const check = cell.querySelector(".area-check");
      if (!limits) check.checked = false;
      cell.querySelector("[name=showArea]").value = String(check.checked);
      const variables = limits ? `${limits[1]} ${limits[2]}`.toLowerCase().match(/[a-z]+/g) ?? [] : [];
      const parameter = signature?.[2].toLowerCase() ?? (variables.includes("y") ? "y" : "x");
      const argument = cell.querySelector(".area-argument");
      argument.hidden = !variables.includes(parameter);
      argument.querySelector("span").textContent = `at ${parameter} =`;
    }
  }

  function renderLegend() {
    for (const label of document.querySelectorAll("#plot .legend code")) {
      label.replaceChildren(notation(label.textContent));
    }
  }

  function updateAddButton() {
    add.hidden = false;
    add.disabled = cells.children.length >= Number(cells.dataset.limit);
    add.title = add.disabled ? `Up to ${cells.dataset.limit} cells` : "Add a function cell";
  }

  cells.addEventListener("input", event => {
    if (event.target.matches("input[type=text]")) renderField(event.target);
    if (event.target.matches(".area-check")) {
      event.target.closest(".cell").querySelector("[name=showArea]").value = String(event.target.checked);
    }
  });
  for (const button of cells.querySelectorAll("button")) button.hidden = false;
  function setHidden(cell, hidden) {
    cell.querySelector("[name=hidden]").value = String(hidden);
    const eye = cell.querySelector(".visibility");
    eye.setAttribute("aria-pressed", String(!hidden));
    eye.title = hidden ? "Show curve" : "Hide curve";
  }
  // Keep a blank cell available even when the user deletes the last one.
  const blankCell = cells.firstElementChild.cloneNode(true);
  blankCell.querySelector("[name=areaAt]").value = "1";
  setHidden(blankCell, false);
  for (const input of blankCell.querySelectorAll("input[type=text]")) {
    input.defaultValue = "";
    input.value = "";
    renderField(input);
  }
  cells.addEventListener("click", event => {
    const eye = event.target.closest(".visibility");
    if (eye) {
      setHidden(eye.closest(".cell"), eye.getAttribute("aria-pressed") === "true");
      cells.closest("form").requestSubmit();
      return;
    }
    const button = event.target.closest(".remove-cell");
    if (!button) return;
    const cell = button.closest(".cell");
    const neighbor = cell.nextElementSibling ?? cell.previousElementSibling;
    cell.remove();
    updateAddButton();
    (neighbor?.querySelector(".remove-cell") ?? add).focus();
    cells.closest("form").requestSubmit();
  });
  add.addEventListener("click", () => {
    const cell = blankCell.cloneNode(true);
    cells.append(cell);
    updateAddButton();
    cell.querySelector("[name=binding]").focus();
  });
  for (const input of cells.querySelectorAll("input[type=text]")) renderField(input);
  document.querySelector("#plane").addEventListener("htmx:afterSwap", renderLegend);
  renderLegend();
  updateAddButton();
})();
