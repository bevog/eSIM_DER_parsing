(() => {
  const logEl = document.getElementById("log");
  const inputPath = document.getElementById("inputPath");
  const outputPath = document.getElementById("outputPath");
  const filePick = document.getElementById("filePick");
  const dropZone = document.getElementById("dropZone");
  const btnConvert = document.getElementById("btnConvert");
  const btnClear = document.getElementById("btnClear");
  const btnOpenOut = document.getElementById("btnOpenOut");
  const btnCopyLog = document.getElementById("btnCopyLog");
  const btnCopyAsn1 = document.getElementById("btnCopyAsn1");
  const btnCopyTlv = document.getElementById("btnCopyTlv");
  const modeHint = document.getElementById("modeHint");
  const formatCard = document.getElementById("formatCard");
  const annexCard = document.getElementById("annexCard");
  const asn1Pane = document.getElementById("asn1Pane");
  const tlvPane = document.getElementById("tlvPane");
  const syncScroll = document.getElementById("syncScroll");
  const showLineNums = document.getElementById("showLineNums");
  const btnHideAnnex = document.getElementById("btnHideAnnex");
  const appRoot = document.getElementById("appRoot") || document.querySelector(".app");
  const statusPill = document.getElementById("statusPill");
  const appFooter = document.getElementById("appFooter");

  let lastOutput = "";
  let uploadedName = "";
  let scrollSyncing = false;
  let lastAsn1Raw = "";
  let lastTlvRaw = "";
  let dragDepth = 0;

  function setStatus(state, text) {
    if (!statusPill) return;
    statusPill.dataset.state = state || "idle";
    statusPill.textContent = text || "Ready";
  }

  function appendLog(t) {
    logEl.textContent += t.endsWith("\n") ? t : t + "\n";
    logEl.scrollTop = logEl.scrollHeight;
  }

  function selected(name) {
    const el = document.querySelector(`input[name="${name}"]:checked`);
    return el ? el.value : "";
  }

  async function copyText(text, okMsg) {
    if (!text) {
      appendLog("Nothing to copy.\n");
      return;
    }
    try {
      await navigator.clipboard.writeText(text);
      appendLog((okMsg || "Copied.") + "\n");
      setStatus("ok", okMsg || "Copied");
    } catch (e) {
      appendLog("Copy failed: " + e + "\n");
      setStatus("err", "Copy failed");
    }
  }

  function hideAnnexPanes() {
    annexCard.hidden = true;
    asn1Pane.textContent = "";
    tlvPane.textContent = "";
    lastAsn1Raw = "";
    lastTlvRaw = "";
    if (appRoot) appRoot.classList.remove("annex-wide");
  }

  function withLineNumbers(text) {
    if (!text) return "";
    const lines = text.split("\n");
    const width = String(Math.max(lines.length, 1)).length;
    return lines
      .map((line, i) => {
        const n = String(i + 1).padStart(width, " ");
        return n + " | " + line;
      })
      .join("\n");
  }

  function renderAnnexPanes() {
    const numbered = showLineNums && showLineNums.checked;
    asn1Pane.textContent = numbered ? withLineNumbers(lastAsn1Raw) : lastAsn1Raw || "";
    tlvPane.textContent = numbered ? withLineNumbers(lastTlvRaw) : lastTlvRaw || "";
  }

  function showAnnexPanes(asn1, tlv) {
    lastAsn1Raw = asn1 || "";
    lastTlvRaw = tlv || "";
    renderAnnexPanes();
    annexCard.hidden = false;
    if (appRoot) appRoot.classList.add("annex-wide");
    asn1Pane.scrollTop = 0;
    tlvPane.scrollTop = 0;
  }

  if (showLineNums) {
    showLineNums.addEventListener("change", () => {
      if (!annexCard.hidden) renderAnnexPanes();
    });
  }

  function onPaneScroll(source, target) {
    if (!syncScroll.checked || scrollSyncing) return;
    scrollSyncing = true;
    const maxS = source.scrollHeight - source.clientHeight;
    const maxT = target.scrollHeight - target.clientHeight;
    if (maxS > 0 && maxT > 0) {
      target.scrollTop = (source.scrollTop / maxS) * maxT;
    } else {
      target.scrollTop = source.scrollTop;
    }
    const maxSX = source.scrollWidth - source.clientWidth;
    const maxTX = target.scrollWidth - target.clientWidth;
    if (maxSX > 0 && maxTX > 0) {
      target.scrollLeft = (source.scrollLeft / maxSX) * maxTX;
    }
    requestAnimationFrame(() => {
      scrollSyncing = false;
    });
  }

  asn1Pane.addEventListener("scroll", () => onPaneScroll(asn1Pane, tlvPane));
  tlvPane.addEventListener("scroll", () => onPaneScroll(tlvPane, asn1Pane));
  btnHideAnnex.addEventListener("click", hideAnnexPanes);
  btnCopyAsn1.addEventListener("click", () => copyText(lastAsn1Raw, "ASN.1 pane copied."));
  btnCopyTlv.addEventListener("click", () => copyText(lastTlvRaw, "TLV pane copied."));
  btnCopyLog.addEventListener("click", () => copyText(logEl.textContent, "Log copied."));

  function refreshHints() {
    const mode = selected("mode");
    const format = selected("format");
    formatCard.style.opacity = mode === "compile" ? "0.45" : "1";
    formatCard.querySelectorAll("input").forEach((i) => {
      i.disabled = mode === "compile";
    });
    const hints = {
      export:
        format === "json"
          ? "DER or PEM → full JSON (summary + every PE + embedded ASN.1 Value Notation)"
          : format === "tlv"
            ? "DER or PEM → hierarchical TLV hex dump (FAE: inspect tag/length/value structure)"
            : format === "annex"
              ? "DER or PEM → Annex C side-by-side (ASN.1 Value Notation | DER TLV), dual panes + .annex.txt"
              : "DER or PEM → full ASN.1 Value Notation text (.txt)",
      compile: "ASN.1 text → binary DER profile package",
      decode:
        format === "json"
          ? "DER or PEM → full JSON document (same rich export)"
          : format === "tlv"
            ? "DER or PEM → hierarchical TLV hex dump (structure view)"
            : format === "annex"
              ? "DER or PEM → Annex C dual-column view (ASN.1 | TLV)"
              : "DER or PEM → human-readable decode summary text",
    };
    modeHint.textContent = hints[mode] || "";
  }

  function suggestOutputPath() {
    const input = inputPath.value.trim();
    if (!input) return;
    const mode = selected("mode");
    const format = mode === "compile" ? "text" : selected("format");
    let ext = ".txt";
    if (mode === "compile") ext = ".der";
    else if (format === "json") ext = ".json";
    else if (format === "tlv") ext = ".tlv";
    else if (format === "annex") ext = ".annex.txt";
    else ext = ".txt";

    let name = input.replace(/^.*[\\/]/, "");
    name = name.replace(/\.rename2der$/i, "");
    name = name.replace(/\.annex\.txt$/i, "");
    name = name.replace(/\.(der|pem|bin|txt|json|tlv|asn1|asn|cer)$/i, "");
    name = name.replace(/(_decode|_tlv)$/i, "");
    const dir = input.replace(/[\\/][^\\/]*$/, "");
    const sep = input.includes("\\") ? "\\" : "/";
    let outName = name + ext;
    if (mode === "decode") outName = name + "_decode" + ext;
    if (dir && dir !== input) {
      outputPath.value = dir + sep + outName;
    } else {
      outputPath.value = outName;
    }
  }

  document.querySelectorAll('input[name="mode"], input[name="format"]').forEach((el) => {
    el.addEventListener("change", () => {
      refreshHints();
      suggestOutputPath();
    });
  });
  inputPath.addEventListener("change", suggestOutputPath);
  inputPath.addEventListener("blur", suggestOutputPath);
  refreshHints();

  async function ingestFile(f) {
    if (!f) return;
    if (f.path) {
      inputPath.value = f.path;
      uploadedName = "";
      appendLog(`Selected path: ${f.path}\n`);
      suggestOutputPath();
      setStatus("ok", f.name || "File selected");
      return;
    }
    appendLog(`Uploading ${f.name} (${f.size} bytes) to local engine…\n`);
    setStatus("busy", "Uploading…");
    const fd = new FormData();
    fd.append("file", f, f.name);
    try {
      const res = await fetch("/api/upload", { method: "POST", body: fd });
      const data = await res.json();
      if (!data.ok) {
        appendLog("Upload failed: " + data.message + "\n");
        setStatus("err", "Upload failed");
        return;
      }
      inputPath.value = data.path;
      uploadedName = f.name;
      appendLog(`Stored as: ${data.path}\n`);
      suggestOutputPath();
      setStatus("ok", "Ready · " + f.name);
    } catch (e) {
      appendLog("Upload error: " + e + "\n");
      setStatus("err", "Upload error");
    }
  }

  dropZone.addEventListener("click", () => filePick.click());
  dropZone.addEventListener("keydown", (e) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      filePick.click();
    }
  });
  filePick.addEventListener("change", async () => {
    const f = filePick.files && filePick.files[0];
    await ingestFile(f);
  });

  function isFileDrag(e) {
    if (!e.dataTransfer) return false;
    return Array.from(e.dataTransfer.types || []).includes("Files");
  }

  ["dragenter", "dragover"].forEach((evt) => {
    window.addEventListener(evt, (e) => {
      if (!isFileDrag(e)) return;
      e.preventDefault();
    });
  });

  window.addEventListener("dragenter", (e) => {
    if (!isFileDrag(e)) return;
    dragDepth += 1;
    if (appRoot) appRoot.classList.add("drag-over");
  });
  window.addEventListener("dragleave", (e) => {
    if (!isFileDrag(e)) return;
    dragDepth = Math.max(0, dragDepth - 1);
    if (dragDepth === 0 && appRoot) appRoot.classList.remove("drag-over");
  });
  window.addEventListener("drop", async (e) => {
    if (!isFileDrag(e)) return;
    e.preventDefault();
    dragDepth = 0;
    if (appRoot) appRoot.classList.remove("drag-over");
    const f = e.dataTransfer.files && e.dataTransfer.files[0];
    if (f) await ingestFile(f);
  });
  dropZone.addEventListener("dragover", (e) => {
    if (!isFileDrag(e)) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = "copy";
  });

  btnClear.addEventListener("click", () => {
    logEl.textContent = "";
    setStatus("idle", "Ready");
  });

  btnOpenOut.addEventListener("click", async () => {
    const path = outputPath.value || lastOutput;
    if (!path) {
      appendLog("No output path yet.\n");
      setStatus("err", "No output path");
      return;
    }
    await fetch("/api/open", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path }),
    });
  });

  async function runConvert() {
    const mode = selected("mode");
    const format = selected("format");
    const payload = {
      input: inputPath.value.trim(),
      output: outputPath.value.trim(),
      mode,
      format: mode === "compile" ? "text" : format,
      verbose: document.getElementById("verbose").checked,
      openAfter: document.getElementById("openAfter").checked,
    };
    if (!payload.input) {
      appendLog("Please choose an input file.\n");
      setStatus("err", "Input required");
      return;
    }
    btnConvert.disabled = true;
    hideAnnexPanes();
    setStatus("busy", "Converting…");
    appendLog("\n" + "=".repeat(56) + "\nConverting…\n");
    try {
      const res = await fetch("/api/convert", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      const data = await res.json();
      if (data.log) appendLog(data.log);
      if (data.viewMode === "annex" && (data.asn1Pane || data.tlvPane)) {
        showAnnexPanes(data.asn1Pane, data.tlvPane);
        appendLog(
          "Annex C dual panes shown below (ASN.1 Format | DER TLV encoding).\n" +
            "Full monospaced side-by-side file was also written to disk.\n"
        );
      } else if (data.preview) {
        appendLog("\n--- preview ---\n");
        appendLog(data.preview);
        appendLog("\n--- end preview ---\n");
      }
      if (data.ok) {
        lastOutput = data.output || "";
        if (data.output) outputPath.value = data.output;
        appendLog(
          `OK · input=${data.inputFormat || "?"} · ${data.bytes || 0} bytes · ICCID=${data.iccid || "?"} · elements=${data.elements || "?"}\n` +
            `Saved: ${data.output}\n`
        );
        const label = uploadedName || (data.output || "done").split(/[\\/]/).pop();
        setStatus("ok", `OK · ${label}`);
      } else {
        appendLog("FAILED: " + (data.message || "unknown error") + "\n");
        setStatus("err", data.message || "Conversion failed");
      }
    } catch (e) {
      appendLog("Request error: " + e + "\n");
      setStatus("err", "Request error");
    } finally {
      btnConvert.disabled = false;
    }
  }

  btnConvert.addEventListener("click", runConvert);

  window.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
      e.preventDefault();
      if (!btnConvert.disabled) runConvert();
    }
  });

  fetch("/api/info")
    .then((r) => r.json())
    .then((info) => {
      const ver = info.version || "?";
      if (appFooter) {
        appFooter.textContent =
          `v${ver} · GSMA TS.48 / TCA eUICC Profile Package (SAIP) · Annex C dual view`;
      }
      appendLog(
        `eSIM Profile Converter v${ver}\n` +
          `Integrated engine: ${info.engine}\n` +
          `Drop a file onto the page, or use Browse / path field.\n` +
          `Tip: choose “Annex C side-by-side” to view ASN.1 Value Notation and DER TLV hex like TCA Annex C.\n`
      );
      if (info.startupInput) {
        inputPath.value = info.startupInput;
        suggestOutputPath();
        appendLog(`Startup input: ${info.startupInput}\n`);
        setStatus("ok", "Startup file loaded");
      }
    })
    .catch(() => appendLog("Ready.\n"));
})();
