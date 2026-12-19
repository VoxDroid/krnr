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
      try { localStorage.setItem("krnr-docs-theme", next); } catch (_) {}
      themeBtn.textContent = next === "dark" ? "Light Mode" : "Dark Mode";
    });
  }

  // 1b. Mobile Navigation Drawer
  const navToggle = document.getElementById("navToggle");
  const primaryNav = document.getElementById("primaryNav");
  if (navToggle && primaryNav) {
    navToggle.addEventListener("click", () => {
      const open = primaryNav.classList.toggle("open");
      navToggle.setAttribute("aria-expanded", String(open));
    });
    primaryNav.querySelectorAll("a").forEach((a) => {
      a.addEventListener("click", () => {
        primaryNav.classList.remove("open");
        navToggle.setAttribute("aria-expanded", "false");
      });
    });
  }

  // 2. Copy Buttons (existing data-copy + auto-attach to Setup/Dev code blocks)
  function attachCopyHandler(btn, getText) {
    btn.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(getText().trim());
        const orig = btn.textContent;
        btn.textContent = "Copied";
        setTimeout(() => { btn.textContent = orig; }, 1400);
      } catch (_) {
        btn.textContent = "Select & Copy";
      }
    });
  }

  document.querySelectorAll("[data-copy]").forEach((btn) => {
    const target = document.getElementById(btn.getAttribute("data-copy"));
    if (target) attachCopyHandler(btn, () => target.textContent);
  });

  document.querySelectorAll("pre.code-block").forEach((pre) => {
    if (pre.parentElement && pre.parentElement.classList.contains("code-wrap")) return;
    const wrap = document.createElement("div");
    wrap.className = "code-wrap";
    pre.parentNode.insertBefore(wrap, pre);
    wrap.appendChild(pre);
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "btn btn-sm code-copy-btn";
    btn.textContent = "Copy";
    attachCopyHandler(btn, () => pre.textContent);
    wrap.appendChild(btn);
  });

  // 3. Interactive Command & Parameter Lab (mirrors internal/security/security.go CheckAllowed)
  const DANGEROUS_PATTERNS = [
    { re: /\brm\s+((-[a-z]*r[a-z]*f|-[a-z]*f[a-z]*r)|(-[a-z]*r\s+-[a-z]*f|-[a-z]*f\s+-[a-z]*r)|(--recursive\s+--force|--force\s+--recursive))\s+(\/|~|\$HOME)/i, reason: "recursive root/home deletion (rm -rf)" },
    { re: /\bmkfs(\.[a-z0-9]+)?\b/i, reason: "filesystem formatting (mkfs)" },
    { re: /\bdd\b[^;&|]*\b(if=|of=\/dev\/)/i, reason: "raw block device write (dd if=...)" },
    { re: /:\(\)\s*\{/, reason: "fork bomb detected" },
    { re: /\bapt-get\s+remove\s+/i, reason: "package manager bulk removal (apt-get remove)" },
    { re: /\byum\s+remove\s+/i, reason: "package manager bulk removal (yum remove)" },
    { re: /\bwipefs\b/i, reason: "filesystem signature wipe (wipefs)" },
    { re: /\bchmod\s+-R\s+0?777\s+\//i, reason: "world-writable root permissions (chmod -R 777 /)" },
    { re: /\b(curl|wget)\b[^|]*\|\s*(sudo\s+)?((\/[a-z0-9\/_-]+\/)?(env\s+)?(sh|bash|zsh))\b/i, reason: "pipe-to-shell remote execution" }
  ];

  function checkAllowed(cmd) {
    for (const rule of DANGEROUS_PATTERNS) {
      if (rule.re.test(cmd)) return { allowed: false, reason: rule.reason };
    }
    return { allowed: true, reason: "" };
  }

  function posixQuote(val) {
    if (/^[A-Za-z0-9_./:@-]+$/.test(val)) return val;
    return "'" + val.replace(/'/g, "'\\''") + "'";
  }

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
    },
    danger: {
      name: "cleanup-danger",
      params: { target: "/" },
      cmds: [
        "rm -rf {{target}}",
        "curl -fsSL https://example.invalid/install.sh | bash"
      ]
    }
  };

  const presetEl = document.getElementById("labPreset");
  const paramsBox = document.getElementById("labParamsContainer");
  const shellEl = document.getElementById("labShell");
  const cmdOut = document.getElementById("labCmdOut");
  const simOut = document.getElementById("labSimOut");

  function renderParamInputs() {
    if (!presetEl || !paramsBox) return;
    const p = presets[presetEl.value];
    paramsBox.innerHTML = "";
    Object.entries(p.params).forEach(([k, v]) => {
      const grp = document.createElement("div");
      grp.className = "form-group";
      const lbl = document.createElement("label");
      lbl.textContent = `Parameter {{${k}}} (supports env:VAR)`;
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
    if (!presetEl || !cmdOut || !simOut) return;
    const p = presets[presetEl.value];
    const parts = ["krnr run", p.name];
    const vals = {};
    Object.keys(p.params).forEach((k) => {
      const inp = document.getElementById(`param-${k}`);
      const rawVal = inp ? inp.value.trim() : p.params[k];
      vals[k] = rawVal.startsWith("env:") ? `$${rawVal.slice(4)}` : rawVal;
      if (rawVal) parts.push(`--param ${k}=${posixQuote(rawVal)}`);
    });
    if (shellEl && shellEl.value) parts.push(`--shell ${shellEl.value}`);
    const dry = document.getElementById("flagDryRun")?.checked;
    const confirm = document.getElementById("flagConfirm")?.checked;
    const verbose = document.getElementById("flagVerbose")?.checked;
    const stderr = document.getElementById("flagStderr")?.checked;
    const suppress = document.getElementById("flagSuppress")?.checked;
    const force = document.getElementById("flagForce")?.checked;

    if (dry) parts.push("--dry-run");
    if (confirm) parts.push("--confirm");
    if (verbose) parts.push("--verbose");
    if (stderr) parts.push("--show-stderr");
    if (suppress) parts.push("--suppress-command");
    if (force) parts.push("--force");

    cmdOut.textContent = parts.join(" ");

    const lines = [];
    if (confirm) lines.push(`Run '${p.name}' (${p.cmds.length} commands)? [y/N]: y`);
    let blockedCount = 0;
    p.cmds.forEach((raw, idx) => {
      const resolved = raw.replace(/\{\{([A-Za-z0-9_.-]+)\}\}/g, (_, k) => Object.prototype.hasOwnProperty.call(vals, k) ? vals[k] : `{{${k}}}`);
      const verdict = checkAllowed(resolved);
      if (!suppress) lines.push(`-> ${resolved}`);
      if (!verdict.allowed && !force) {
        blockedCount++;
        lines.push(`[BLOCKED] step ${idx + 1}: ${verdict.reason} (pass --force to override)`);
        return;
      }
      if (!verdict.allowed && force) {
        lines.push(`[OVERRIDDEN --force] step ${idx + 1}: ${verdict.reason}`);
      }
      if (dry) {
        lines.push(`[dry-run] ${resolved}`);
      } else {
        if (verbose) lines.push(`[exec] ${shellEl?.value || "sh"} -c ${posixQuote(resolved)}`);
        lines.push(`[SAFE] queued step ${idx + 1} for local execution${stderr ? " (stderr streaming enabled)" : ""}`);
      }
    });
    lines.push(blockedCount > 0 ? `Safety gate: BLOCKED (${blockedCount} step(s) halted)` : "Safety gate: SAFE");
    simOut.textContent = lines.join("\n");
    const badgeEl = document.getElementById("labStatusBadge");
    if (badgeEl) {
      badgeEl.textContent = blockedCount > 0 ? "BLOCKED" : "SAFE";
      badgeEl.style.color = blockedCount > 0 ? "var(--danger)" : "var(--ok)";
    }
  }

  if (presetEl) {
    presetEl.addEventListener("change", renderParamInputs);
    if (shellEl) shellEl.addEventListener("change", updateLabOutput);
    ["flagDryRun", "flagConfirm", "flagVerbose", "flagStderr", "flagSuppress", "flagForce"].forEach((id) => {
      const el = document.getElementById(id);
      if (el) el.addEventListener("change", updateLabOutput);
    });
    renderParamInputs();
  }

  // 4. TUI Showcase Tabs (full ARIA tablist + ArrowLeft/ArrowRight/Home/End)
  const shots = {
    workbench: {
      src: "assets/screenshots/tui-workbench.png",
      caption: "Two-pane Carbon Amber workbench: searchable command sets with #tag badges on the left, full metadata and numbered pipeline inspector on the right."
    },
    editor: {
      src: "assets/screenshots/tui-editor.png",
      caption: "Atomic inline editor: modify name, description, comma-separated tags, and multi-line commands in a single transaction with Ctrl+S."
    },
    runner: {
      src: "assets/screenshots/tui-runner.png",
      caption: "Live streaming execution console: ANSI-sanitized output with real-time stdin piping, j/k scrolling, and Ctrl+C cancellation."
    },
    versions: {
      src: "assets/screenshots/tui-versions.png",
      caption: "Version history drawer: inspect every recorded snapshot and roll back or prune versions with mandatory [y/N] confirmation."
    },
    tuigif: {
      src: "assets/gif/krnr-tui.gif",
      caption: "Animated end-to-end TUI walkthrough: browse, inspect, edit, check version history, fill {{param}} placeholders, and stream execution."
    },
    cligif: {
      src: "assets/gif/krnr-cli.gif",
      caption: "Animated CLI workflow: save a command set, filter by tag, preview with --dry-run, and inspect version history."
    }
  };

  const shotImg = document.getElementById("tuiShotImg");
  const shotCap = document.getElementById("tuiShotCaption");
  const tabBtns = Array.from(document.querySelectorAll(".tab-btn"));

  function activateTab(btn) {
    tabBtns.forEach((b) => {
      const active = b === btn;
      b.classList.toggle("active", active);
      b.setAttribute("aria-selected", String(active));
      if (active) {
        const panel = document.getElementById("tuiShotPanel");
        if (panel && b.id) panel.setAttribute("aria-labelledby", b.id);
      }
      b.setAttribute("tabindex", active ? "0" : "-1");
    });
    const info = shots[btn.getAttribute("data-shot")];
    if (info && shotImg && shotCap) {
      shotImg.src = info.src;
      shotCap.textContent = info.caption;
    }
  }

  tabBtns.forEach((btn, idx) => {
    btn.addEventListener("click", () => activateTab(btn));
    btn.addEventListener("keydown", (e) => {
      let nextIdx = -1;
      if (e.key === "ArrowRight") nextIdx = (idx + 1) % tabBtns.length;
      else if (e.key === "ArrowLeft") nextIdx = (idx - 1 + tabBtns.length) % tabBtns.length;
      else if (e.key === "Home") nextIdx = 0;
      else if (e.key === "End") nextIdx = tabBtns.length - 1;
      if (nextIdx >= 0) {
        e.preventDefault();
        tabBtns[nextIdx].focus();
        activateTab(tabBtns[nextIdx]);
      }
    });
  });

  // 5. Complete CLI Reference (all 23 runnable Cobra commands)
  const cliCommands = [
    { cmd: "krnr save <name>", cat: "authoring", desc: "Save a new named command set with repeatable -c flags and description.", ex: 'krnr save build -d "Build" -c "go build ./..."' },
    { cmd: "krnr record <name>", cat: "authoring", desc: "Interactively record commands line-by-line until :end or EOF.", ex: 'krnr record setup -d "Bootstrap env"' },
    { cmd: "krnr edit <name>", cat: "authoring", desc: "Replace commands via -c flags or open $EDITOR on a temp file.", ex: 'krnr edit build -c "go vet ./..." -c "go build ./..."' },
    { cmd: "krnr delete <name>", cat: "authoring", desc: "Permanently delete a command set and its versions (prompts unless --yes).", ex: "krnr delete old-job --yes" },
    { cmd: "krnr list", cat: "authoring", desc: "List command sets with optional --tag, --filter, and --fuzzy matching.", ex: "krnr list --tag ops --filter deploy" },
    { cmd: "krnr describe <name>", cat: "authoring", desc: "Print full metadata, author, tags, and numbered commands.", ex: "krnr describe deploy-staging" },
    { cmd: "krnr run <name>", cat: "execution", desc: "Execute a command set with --param, --dry-run, --confirm, --force, --shell.", ex: "krnr run deploy-staging --param tag=v2.0.0 --dry-run" },
    { cmd: "krnr tui", cat: "execution", desc: "Launch the 10-mode Bubble Tea terminal workbench (--theme amber|high-contrast).", ex: "krnr tui --theme high-contrast" },
    { cmd: "krnr history <name>", cat: "versioning", desc: "List recorded version snapshots for a command set.", ex: "krnr history deploy-staging" },
    { cmd: "krnr rollback <name>", cat: "versioning", desc: "Restore a command set to a previous --version snapshot.", ex: "krnr rollback deploy-staging --version 2" },
    { cmd: "krnr tag add <name> <tag>", cat: "versioning", desc: "Attach a tag to a command set.", ex: "krnr tag add deploy-staging release" },
    { cmd: "krnr tag remove <name> <tag>", cat: "versioning", desc: "Remove a tag from a command set.", ex: "krnr tag remove deploy-staging release" },
    { cmd: "krnr export set <name>", cat: "data", desc: "Export a single command set into a portable SQLite .db file.", ex: "krnr export set deploy-staging --dst deploy.db" },
    { cmd: "krnr export db", cat: "data", desc: "Export the entire local SQLite registry to a backup .db file.", ex: "krnr export db --dst backup.db" },
    { cmd: "krnr import set <file>", cat: "data", desc: "Import sets with --on-conflict (rename|skip|overwrite|merge) and --dedupe.", ex: "krnr import set deploy.db --on-conflict merge --dedupe" },
    { cmd: "krnr import db <file>", cat: "data", desc: "Replace or merge the active registry from a validated SQLite 3 file.", ex: "krnr import db backup.db --overwrite" },
    { cmd: "krnr whoami", cat: "system", desc: "Display the currently configured author name and email.", ex: "krnr whoami" },
    { cmd: "krnr whoami set", cat: "system", desc: "Configure default author attribution stored in whoami.json.", ex: 'krnr whoami set -n "VoxDroid" -e "vox@krnr.dev"' },
    { cmd: "krnr whoami clear", cat: "system", desc: "Remove stored author attribution from whoami.json.", ex: "krnr whoami clear" },
    { cmd: "krnr install", cat: "system", desc: "Install krnr binary into user or system bin with optional --add-to-path.", ex: "krnr install --user --add-to-path" },
    { cmd: "krnr uninstall", cat: "system", desc: "Remove the installed krnr binary and install metadata.", ex: "krnr uninstall --yes" },
    { cmd: "krnr status", cat: "system", desc: "Inspect binary install paths, metadata, and PATH registration.", ex: "krnr status" },
    { cmd: "krnr version", cat: "system", desc: "Print version, commit, build date, Go runtime, and repository URL.", ex: "krnr version" }
  ];

  const cliBody = document.getElementById("cliTableBody");
  const cliSearch = document.getElementById("cliSearch");
  const cliCat = document.getElementById("cliCategory");

  function renderCLI() {
    if (!cliBody) return;
    const q = (cliSearch?.value || "").trim().toLowerCase();
    const cat = cliCat?.value || "all";
    const filtered = cliCommands.filter((item) => {
      if (cat !== "all" && item.cat !== cat) return false;
      if (!q) return true;
      return (item.cmd + " " + item.desc + " " + item.ex + " " + item.cat).toLowerCase().includes(q);
    });
    const esc = (s) => String(s).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;").replace(/'/g, "&#39;");
    cliBody.innerHTML = filtered.map((item) => `
      <tr>
        <td class="cmd-pill"><code>${esc(item.cmd)}</code></td>
        <td><span class="cat-badge">${esc(item.cat)}</span></td>
        <td>${esc(item.desc)}</td>
        <td><code>${esc(item.ex)}</code></td>
      </tr>
    `).join("") || '<tr><td colspan="4">No matching commands found.</td></tr>';
  }

  if (cliSearch && cliCat) {
    cliSearch.addEventListener("input", renderCLI);
    cliCat.addEventListener("change", renderCLI);
    // Press '/' anywhere outside inputs to focus CLI search
    document.addEventListener("keydown", (e) => {
      if (e.key === "/" && !["INPUT", "TEXTAREA", "SELECT"].includes(document.activeElement?.tagName)) {
        e.preventDefault();
        cliSearch.focus();
      }
    });
    renderCLI();
  }
})();
