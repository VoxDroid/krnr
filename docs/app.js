(function () {
  "use strict";

  // 1. Light / Dark Theme Toggle
  const root = document.documentElement;
  const themeBtn = document.getElementById("themeToggle");
  const savedTheme = localStorage.getItem("krnr-docs-theme") || "dark";
  root.setAttribute("data-theme", savedTheme);
  if (themeBtn) {
    themeBtn.textContent = savedTheme === "dark" ? "Light Mode" : "Dark Mode";
    themeBtn.addEventListener("click", () => {
      const next = root.getAttribute("data-theme") === "dark" ? "light" : "dark";
      root.setAttribute("data-theme", next);
      localStorage.setItem("krnr-docs-theme", next);
      themeBtn.textContent = next === "dark" ? "Light Mode" : "Dark Mode";
    });
  }

  // 2. Copy Buttons
  document.querySelectorAll("[data-copy]").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const target = document.getElementById(btn.getAttribute("data-copy"));
      if (!target) return;
      try {
        await navigator.clipboard.writeText(target.textContent.trim());
        const orig = btn.textContent;
        btn.textContent = "Copied";
        setTimeout(() => { btn.textContent = orig; }, 1400);
      } catch (_) {
        btn.textContent = "Select & Copy";
      }
    });
  });

  // 3. Interactive Command & Parameter Lab
  const presets = {
    deploy: {
      name: "deploy-prod",
      params: { tag: "v2.0.0", env: "prod" },
      cmds: [
        "go test -race ./...",
        "docker build -t app:{{tag}} .",
        "kubectl set image deploy/api api=app:{{tag}} -n {{env}}"
      ]
    },
    snapshot: {
      name: "db-snapshot",
      params: { date: "2026-12-19" },
      cmds: [
        "krnr export db --dst backups/krnr-{{date}}.db",
        "sha256sum backups/krnr-{{date}}.db"
      ]
    },
    verify: {
      name: "ci-verify",
      params: { min_pct: "100.0" },
      cmds: [
        "go test -race -covermode=atomic -coverprofile=coverage.out ./...",
        "python3 scripts/cov2lcov.py coverage.out coverage.lcov --min-pct {{min_pct}}",
        "go vet ./..."
      ]
    },
    release: {
      name: "release-cut",
      params: { ver: "2.0.0" },
      cmds: [
        "git tag -s v{{ver}} -m 'Release v{{ver}}'",
        "git push origin v{{ver}}"
      ]
    }
  };

  const presetEl = document.getElementById("labPreset");
  const paramsBox = document.getElementById("labParamsContainer");
  const shellEl = document.getElementById("labShell");
  const cmdOut = document.getElementById("labCmdOut");
  const simOut = document.getElementById("labSimOut");

  function renderParamInputs() {
    const p = presets[presetEl.value];
    paramsBox.innerHTML = "";
    Object.entries(p.params).forEach(([k, v]) => {
      const grp = document.createElement("div");
      grp.className = "form-group";
      const lbl = document.createElement("label");
      lbl.textContent = `Parameter {{${k}}}`;
      lbl.setAttribute("for", `param-${k}`);
      const inp = document.createElement("input");
      inp.className = "input";
      inp.id = `param-${k}`;
      inp.value = v;
      inp.addEventListener("input", updateLabOutput);
      grp.appendChild(lbl);
      grp.appendChild(inp);
      paramsBox.appendChild(grp);
    });
    updateLabOutput();
  }

  function updateLabOutput() {
    const p = presets[presetEl.value];
    const parts = ["krnr run", p.name];
    const vals = {};
    Object.keys(p.params).forEach((k) => {
      const inp = document.getElementById(`param-${k}`);
      const val = inp ? inp.value.trim() : p.params[k];
      vals[k] = val;
      if (val) parts.push(`--param ${k}=${val}`);
    });
    if (shellEl.value) parts.push(`--shell ${shellEl.value}`);
    const dry = document.getElementById("flagDryRun").checked;
    const confirm = document.getElementById("flagConfirm").checked;
    const verbose = document.getElementById("flagVerbose").checked;
    const stderr = document.getElementById("flagStderr").checked;
    if (dry) parts.push("--dry-run");
    if (confirm) parts.push("--confirm");
    if (verbose) parts.push("--verbose");
    if (stderr) parts.push("--show-stderr");

    cmdOut.textContent = parts.join(" ");

    const lines = [];
    if (confirm) lines.push(`Run '${p.name}' (${p.cmds.length} commands)? [y/N]: y`);
    p.cmds.forEach((raw) => {
      const resolved = raw.replace(/\{\{([A-Za-z0-9_.-]+)\}\}/g, (_, k) => vals[k] || `{{${k}}}`);
      lines.push(`-> ${resolved}`);
      if (dry) {
        lines.push(`[dry-run] ${resolved}`);
      } else {
        if (verbose) lines.push(`[exec] ${shellEl.value || "bash"} -c "${resolved}"`);
        lines.push(`[ok] completed`);
      }
    });
    simOut.textContent = lines.join("\n");
  }

  if (presetEl) {
    presetEl.addEventListener("change", renderParamInputs);
    shellEl.addEventListener("change", updateLabOutput);
    ["flagDryRun", "flagConfirm", "flagVerbose", "flagStderr"].forEach((id) => {
      const el = document.getElementById(id);
      if (el) el.addEventListener("change", updateLabOutput);
    });
    renderParamInputs();
  }

  // 4. TUI Gallery Tabs
  const shots = {
    workbench: {
      src: "assets/screenshots/tui-workbench.png",
      caption: "Two-pane Carbon Amber workbench: searchable command sets with #tag badges on the left, full metadata and numbered pipeline inspector on the right."
    },
    editor: {
      src: "assets/screenshots/tui-editor.png",
      caption: "Atomic command set editor supporting multi-line commands, comma-separated tags, inline security validation, and single-snapshot Ctrl+S persistence."
    },
    runner: {
      src: "assets/screenshots/tui-runner.png",
      caption: "Live streaming execution console with ANSI sanitization, scrollable log buffer, Ctrl+C cancellation, and interactive stdin piping."
    },
    versions: {
      src: "assets/screenshots/tui-versions.png",
      caption: "Version history drawer displaying every recorded create/update/rollback snapshot with mandatory [y/N] confirmation modals."
    },
    tuigif: {
      src: "assets/gif/krnr-tui.gif",
      caption: "Animated walkthrough of the v2.0.0 Bubble Tea TUI across browsing, #tag filtering, editing, streaming execution, and version history."
    },
    cligif: {
      src: "assets/gif/krnr-cli.gif",
      caption: "Animated CLI workflow demonstrating save, tag, list, parameterized dry-run execution, and version history."
    }
  };

  const shotImg = document.getElementById("tuiShotImg");
  const shotCap = document.getElementById("tuiShotCaption");
  document.querySelectorAll(".tab-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      document.querySelectorAll(".tab-btn").forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");
      const s = shots[btn.getAttribute("data-shot")];
      if (s && shotImg && shotCap) {
        shotImg.src = s.src;
        shotCap.textContent = s.caption;
      }
    });
  });

  // 5. Searchable CLI Reference
  const cliCommands = [
    { cmd: "krnr tui", cat: "execution", desc: "Launch the 10-mode interactive Bubble Tea TUI workbench (--theme amber|high-contrast)", ex: "krnr tui --theme amber" },
    { cmd: "krnr save <name>", cat: "authoring", desc: "Save a new command set with -d description, repeatable -c commands, and optional author flags", ex: "krnr save deploy -d 'Ship' -c 'go test ./...' -c 'docker build .'" },
    { cmd: "krnr record <name>", cat: "authoring", desc: "Record commands interactively line by line until :end or EOF", ex: "krnr record setup -d 'Bootstrap dev env'" },
    { cmd: "krnr list", cat: "authoring", desc: "List saved command sets with --tag, --filter, and --fuzzy matching", ex: "krnr list --tag ops --filter dep --fuzzy" },
    { cmd: "krnr describe <name>", cat: "authoring", desc: "Inspect full metadata, author, tags, and ordered commands for a set", ex: "krnr describe deploy" },
    { cmd: "krnr run <name>", cat: "execution", desc: "Execute a command set with --param, --dry-run, --confirm, --verbose, --suppress-command, --shell, --show-stderr, --force", ex: "krnr run deploy --param tag=v2.0.0 --dry-run" },
    { cmd: "krnr edit <name>", cat: "authoring", desc: "Replace commands via -c flags or open in $EDITOR", ex: "krnr edit deploy -c 'go test -race ./...'" },
    { cmd: "krnr delete <name>", cat: "authoring", desc: "Permanently delete a command set and its versions/tags (--yes to skip prompt)", ex: "krnr delete old-script --yes" },
    { cmd: "krnr tag add", cat: "versioning", desc: "Attach a tag to a command set", ex: "krnr tag add deploy release" },
    { cmd: "krnr tag remove", cat: "versioning", desc: "Remove a tag from a command set", ex: "krnr tag remove deploy release" },
    { cmd: "krnr history <name>", cat: "versioning", desc: "Display recorded version snapshots (newest first) for a command set", ex: "krnr history deploy" },
    { cmd: "krnr rollback <name>", cat: "versioning", desc: "Restore a command set to a previous version number (--version N)", ex: "krnr rollback deploy --version 1" },
    { cmd: "krnr export set", cat: "data", desc: "Export a single command set (with tags and authorship) to a portable .db file", ex: "krnr export set deploy --dst deploy.db" },
    { cmd: "krnr export db", cat: "data", desc: "Checkpoint WAL and export the complete SQLite database", ex: "krnr export db --dst krnr-backup.db" },
    { cmd: "krnr import set", cat: "data", desc: "Import command sets with --on-conflict rename|skip|overwrite|merge and --dedupe", ex: "krnr import set deploy.db --on-conflict merge --dedupe" },
    { cmd: "krnr import db", cat: "data", desc: "Import a full SQLite database (validates SQLite header; --overwrite to replace)", ex: "krnr import db krnr-backup.db --overwrite" },
    { cmd: "krnr install / uninstall", cat: "system", desc: "Install or remove krnr binary (--user, --system, --path, --add-to-path, --dry-run)", ex: "krnr install --user --add-to-path" },
    { cmd: "krnr status / whoami / version", cat: "system", desc: "Inspect binary/PATH status, manage stored author metadata, or print version info", ex: "krnr status && krnr whoami && krnr version" }
  ];

  const cliBody = document.getElementById("cliTableBody");
  const cliSearch = document.getElementById("cliSearch");
  const cliCat = document.getElementById("cliCategory");

  function renderCliTable() {
    if (!cliBody) return;
    const q = (cliSearch ? cliSearch.value : "").trim().toLowerCase();
    const cat = cliCat ? cliCat.value : "all";
    const rows = [];
    cliCommands.forEach((item) => {
      if (cat !== "all" && item.cat !== cat) return;
      const hay = `${item.cmd} ${item.cat} ${item.desc} ${item.ex}`.toLowerCase();
      if (q && !hay.includes(q)) return;
      const tr = document.createElement("tr");

      const tdCmd = document.createElement("td");
      tdCmd.className = "cmd-pill";
      tdCmd.textContent = item.cmd;

      const tdCat = document.createElement("td");
      const badge = document.createElement("span");
      badge.className = "cat-badge";
      badge.textContent = item.cat;
      tdCat.appendChild(badge);

      const tdDesc = document.createElement("td");
      tdDesc.textContent = item.desc;

      const tdEx = document.createElement("td");
      const code = document.createElement("code");
      code.textContent = item.ex;
      tdEx.appendChild(code);

      tr.append(tdCmd, tdCat, tdDesc, tdEx);
      rows.push(tr);
    });
    cliBody.replaceChildren(...rows);
  }

  if (cliSearch) cliSearch.addEventListener("input", renderCliTable);
  if (cliCat) cliCat.addEventListener("change", renderCliTable);
  renderCliTable();
})();
