(() => {
  const logEl = document.getElementById("log");
  const inputPath = document.getElementById("inputPath");
  const outputPath = document.getElementById("outputPath");
  const filePick = document.getElementById("filePick");
  const btnConvert = document.getElementById("btnConvert");
  const btnClear = document.getElementById("btnClear");
  const btnOpenOut = document.getElementById("btnOpenOut");
  const modeHint = document.getElementById("modeHint");
  const formatCard = document.getElementById("formatCard");
  const annexCard = document.getElementById("annexCard");
  const asn1Pane = document.getElementById("asn1Pane");
  const tlvPane = document.getElementById("tlvPane");
  const syncScroll = document.getElementById("syncScroll");
  const showLineNums = document.getElementById("showLineNums");
  const btnHideAnnex = document.getElementById("btnHideAnnex");
  const appRoot = document.querySelector(".app");

  let lastOutput = "";
  let uploadedName = "";
  let scrollSyncing = false;
  let lastAsn1Raw = "";
  let lastTlvRaw = "";

  function appendLog(t) {
    logEl.textContent += t.endsWith("\n") ? t : t + "\n";
    logEl.scrollTop = logEl.scrollHeight;
  }

  function selected(name) {
    const el = document.querySelector(`input[name="${name}"]:checked`);
    return el ? el.value : "";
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
    // Avoid trailing empty line inflating count mismatch display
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
    // Apply the same numbering transform to both so rows stay aligned
    asn1Pane.textContent = numbered ? withLineNumbers(lastAsn1Raw) : lastAsn1Raw || "";
    tlvPane.textContent = numbered ? withLineNumbers(lastTlvRaw) : lastTlvRaw || "";
  }

  function showAnnexPanes(asn1, tlv) {
    lastAsn1Raw = asn1 || "";
    lastTlvRaw = tlv || "";
    // Pad the shorter pane with blank lines so scroll ranges match exactly
    const aLines = lastAsn1Raw.split("\n");
    const tLines = lastTlvRaw.split("\n");
    const n = Math.max(aLines.length, tLines.length);
    while (aLines.length < n) aLines.push("");
    while (tLines.length < n) tLines.push("");
    lastAsn1Raw = aLines.join("\n");
    lastTlvRaw = tLines.join("\n");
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
    // also sync horizontal when useful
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

    // basename without known suffixes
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

  filePick.addEventListener("change", async () => {
    const f = filePick.files && filePick.files[0];
    if (!f) return;
    // Prefer real path if browser exposes it (often empty for security)
    if (f.path) {
      inputPath.value = f.path;
      uploadedName = "";
      appendLog(`Selected path: ${f.path}\n`);
      suggestOutputPath();
      return;
    }
    // Upload to local engine temp storage
    appendLog(`Uploading ${f.name} (${f.size} bytes) to local engine…\n`);
    const fd = new FormData();
    fd.append("file", f, f.name);
    try {
      const res = await fetch("/api/upload", { method: "POST", body: fd });
      const data = await res.json();
      if (!data.ok) {
        appendLog("Upload failed: " + data.message + "\n");
        return;
      }
      inputPath.value = data.path;
      uploadedName = f.name;
      appendLog(`Stored as: ${data.path}\n`);
      suggestOutputPath();
    } catch (e) {
      appendLog("Upload error: " + e + "\n");
    }
  });

  btnClear.addEventListener("click", () => {
    logEl.textContent = "";
  });

  btnOpenOut.addEventListener("click", async () => {
    const path = outputPath.value || lastOutput;
    if (!path) {
      appendLog("No output path yet.\n");
      return;
    }
    await fetch("/api/open", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path }),
    });
  });

  btnConvert.addEventListener("click", async () => {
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
      return;
    }
    btnConvert.disabled = true;
    hideAnnexPanes();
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
      } else {
        appendLog("FAILED: " + (data.message || "unknown error") + "\n");
      }
    } catch (e) {
      appendLog("Request error: " + e + "\n");
    } finally {
      btnConvert.disabled = false;
    }
  });

  // Query params / startup
  fetch("/api/info")
    .then((r) => r.json())
    .then((info) => {
      appendLog(
        `eSIM Profile Converter v${info.version}\n` +
          `Integrated engine: ${info.engine}\n` +
          `Screen-friendly responsive UI (uses full browser window).\n\n` +
          `Tip: choose “Annex C side-by-side” to view ASN.1 Value Notation and DER TLV hex like TCA Annex C.\n`
      );
    })
    .catch(() => appendLog("Ready.\n"));
})();
