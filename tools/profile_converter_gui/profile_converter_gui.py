#!/usr/bin/env python3
"""
Easy GUI for converting eUICC / eSIM profile packages with sim_reader.

Modes:
  - DER → Parsed export  (ASN.1 text or JSON)
  - Text → DER           (compile)
  - Decode summary       (text or JSON)

Standalone builds (PyInstaller) bundle sim_reader.exe next to / inside the app.
"""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import threading
from pathlib import Path
from tkinter import (
    BOTH,
    DISABLED,
    END,
    LEFT,
    NORMAL,
    RIGHT,
    W,
    X,
    BooleanVar,
    StringVar,
    Tk,
    filedialog,
    messagebox,
    ttk,
)
from tkinter.scrolledtext import ScrolledText

# ---------------------------------------------------------------------------
# Paths / runtime
# ---------------------------------------------------------------------------

APP_TITLE = "eSIM Profile Converter"
APP_VERSION = "1.1.0"

PROFILE_EXTS_DER = (".der", ".rename2der", ".bin")
PROFILE_EXTS_TXT = (".txt", ".asn1", ".asn")


def is_frozen() -> bool:
    return bool(getattr(sys, "frozen", False))


def app_dir() -> Path:
    """Directory containing the exe (frozen) or this script (dev)."""
    if is_frozen():
        return Path(sys.executable).resolve().parent
    return Path(__file__).resolve().parent


def bundle_dir() -> Path:
    """PyInstaller extract dir (_MEIPASS) or app dir."""
    if is_frozen() and hasattr(sys, "_MEIPASS"):
        return Path(sys._MEIPASS)  # type: ignore[attr-defined]
    return app_dir()


def tools_dir() -> Path:
    """tools/ when running from source tree."""
    return app_dir().parent


def find_sim_reader() -> Path | None:
    candidates = [
        # Bundled with frozen app (onefile extract or onedir)
        bundle_dir() / "sim_reader.exe",
        app_dir() / "sim_reader.exe",
        app_dir() / "sim_reader" / "sim_reader.exe",
        # Dev layout: tools/sim_reader/sim_reader.exe
        tools_dir() / "sim_reader" / "sim_reader.exe",
        Path(shutil.which("sim_reader") or ""),
        Path(shutil.which("sim_reader.exe") or ""),
    ]
    for p in candidates:
        if p and p.is_file():
            return p.resolve()
    return None


def profile_base_name(input_path: Path) -> str:
    stem = input_path.name
    lower = stem.lower()
    if lower.endswith(".rename2der"):
        return stem[: -len(".rename2der")]
    return input_path.stem


def default_output_for(input_path: Path, mode: str, out_fmt: str) -> Path:
    base = profile_base_name(input_path)
    parent = input_path.parent
    if mode == "compile":
        return parent / f"{base}.der"
    if mode == "export":
        if out_fmt == "json":
            return parent / f"{base}.json"
        return parent / f"{base}.txt"
    # decode
    if out_fmt == "json":
        return parent / f"{base}_decode.json"
    return parent / f"{base}_decode.txt"


def run_sim_reader(
    exe: Path,
    args: list[str],
    timeout: int = 180,
) -> tuple[int, str, str]:
    cmd = [str(exe), *args]
    creationflags = 0
    if sys.platform == "win32":
        creationflags = getattr(subprocess, "CREATE_NO_WINDOW", 0)
    try:
        proc = subprocess.run(
            cmd,
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=timeout,
            creationflags=creationflags,
            cwd=str(exe.parent),
        )
        return proc.returncode, proc.stdout or "", proc.stderr or ""
    except subprocess.TimeoutExpired:
        return -1, "", "Command timed out."
    except OSError as exc:
        return -1, "", f"Failed to run sim_reader: {exc}"


def pretty_json_if_possible(text: str) -> str:
    text = text.strip()
    if not text:
        return text
    try:
        obj = json.loads(text)
        return json.dumps(obj, indent=2, ensure_ascii=False) + "\n"
    except json.JSONDecodeError:
        return text if text.endswith("\n") else text + "\n"


def fit_window_to_screen(root: Tk) -> None:
    """Size and center the window for the current screen resolution."""
    root.update_idletasks()
    try:
        sw = root.winfo_screenwidth()
        sh = root.winfo_screenheight()
    except Exception:
        sw, sh = 1280, 800

    # Leave room for taskbar / window chrome
    margin_x = max(24, int(sw * 0.03))
    margin_y = max(48, int(sh * 0.06))
    max_w = max(640, sw - 2 * margin_x)
    max_h = max(480, sh - 2 * margin_y)

    # Target ~88% of usable area, with comfortable caps on large monitors
    target_w = int(max_w * 0.92)
    target_h = int(max_h * 0.90)
    target_w = min(target_w, 1200)
    target_h = min(target_h, 900)
    target_w = max(min(target_w, max_w), min(720, max_w))
    target_h = max(min(target_h, max_h), min(560, max_h))

    x = max(0, (sw - target_w) // 2)
    y = max(0, (sh - target_h) // 3)

    root.minsize(min(640, max_w), min(480, max_h))
    root.maxsize(sw, sh)
    root.geometry(f"{target_w}x{target_h}+{x}+{y}")

    # Small / laptop screens: maximize so everything fits without scrolling the OS
    if sw <= 1366 or sh <= 768:
        try:
            root.state("zoomed")
        except Exception:
            pass

    # Scale fonts slightly on high-DPI / large displays
    try:
        dpi = root.winfo_fpixels("1i")
        scale = max(1.0, min(dpi / 96.0, 1.5))
        if scale > 1.05:
            root.tk.call("tk", "scaling", scale)
    except Exception:
        pass


# ---------------------------------------------------------------------------
# GUI
# ---------------------------------------------------------------------------


class ProfileConverterApp:
    MODE_EXPORT = "export"
    MODE_COMPILE = "compile"
    MODE_DECODE = "decode"

    MODE_LABELS = {
        MODE_EXPORT: "DER → Parsed export  (full ASN.1 text or JSON summary)",
        MODE_COMPILE: "Text → DER  (compile ASN.1 Value Notation to binary)",
        MODE_DECODE: "Decode DER  (profile summary only)",
    }

    FMT_TEXT = "text"
    FMT_JSON = "json"
    FMT_HEXDUMP = "hexdump"

    def __init__(self, root: Tk) -> None:
        self.root = root
        self.root.title(f"{APP_TITLE} v{APP_VERSION}")

        found = find_sim_reader()
        self.sim_reader = StringVar(value=str(found) if found else "")
        self.mode = StringVar(value=self.MODE_EXPORT)
        self.out_format = StringVar(value=self.FMT_TEXT)
        self.input_path = StringVar()
        self.output_path = StringVar()
        self.verbose_decode = BooleanVar(value=False)
        self.open_after = BooleanVar(value=True)
        self._busy = False
        self._bundled = found is not None and (
            is_frozen()
            or "sim_reader.exe" in str(found)
            and found.parent in (bundle_dir(), app_dir())
        )

        self._build_style()
        fit_window_to_screen(self.root)
        self._build_ui()
        self._bind_shortcuts()
        self._refresh_mode_ui()
        # Re-fit after widgets exist (accurate metrics)
        self.root.after(50, lambda: fit_window_to_screen(self.root))
        self.root.bind("<Configure>", self._on_root_configure)

        if len(sys.argv) > 1:
            p = Path(sys.argv[1])
            if p.is_file():
                self.input_path.set(str(p.resolve()))
                self._auto_mode_from_input()
                self._suggest_output()

    def _on_root_configure(self, event) -> None:
        # Keep internal layout flexible; only react to root resizes
        if event.widget is self.root:
            pass

    def _build_style(self) -> None:
        style = ttk.Style()
        if sys.platform == "win32":
            try:
                style.theme_use("vista")
            except Exception:
                pass
        style.configure("Title.TLabel", font=("Segoe UI", 14, "bold"))
        style.configure("Hint.TLabel", foreground="#555555", font=("Segoe UI", 9))
        style.configure("Status.TLabel", font=("Segoe UI", 9))
        style.configure("Action.TButton", font=("Segoe UI", 11, "bold"), padding=(16, 8))

    def _build_ui(self) -> None:
        pad = {"padx": 10, "pady": 4}
        main = ttk.Frame(self.root, padding=10)
        main.pack(fill=BOTH, expand=True)
        main.rowconfigure(6, weight=1)
        main.columnconfigure(0, weight=1)

        # Header
        header = ttk.Frame(main)
        header.pack(fill=X, **pad)
        ttk.Label(header, text=APP_TITLE, style="Title.TLabel").pack(side=LEFT)
        sub = "Standalone" if is_frozen() else "Dev"
        ttk.Label(
            header,
            text=f"v{APP_VERSION}  ·  {sub}  ·  GSMA / TCA SAIP profiles",
            style="Hint.TLabel",
        ).pack(side=RIGHT)

        # sim_reader path (collapsed when bundled)
        tool_fr = ttk.LabelFrame(main, text="Engine (sim_reader)", padding=8)
        tool_fr.pack(fill=X, **pad)
        row = ttk.Frame(tool_fr)
        row.pack(fill=X)
        self.tool_entry = ttk.Entry(row, textvariable=self.sim_reader)
        self.tool_entry.pack(side=LEFT, fill=X, expand=True, padx=(0, 8))
        self.tool_browse = ttk.Button(row, text="Browse…", command=self._browse_sim_reader)
        self.tool_browse.pack(side=LEFT)
        if find_sim_reader() and is_frozen():
            self.tool_entry.configure(state="readonly")
            ttk.Label(
                tool_fr,
                text="Bundled sim_reader engine (self-contained).",
                style="Hint.TLabel",
            ).pack(anchor=W, pady=(4, 0))

        # Mode
        mode_fr = ttk.LabelFrame(main, text="Conversion mode", padding=8)
        mode_fr.pack(fill=X, **pad)
        for key, label in self.MODE_LABELS.items():
            ttk.Radiobutton(
                mode_fr,
                text=label,
                value=key,
                variable=self.mode,
                command=self._on_mode_change,
            ).pack(anchor=W, pady=1)
        self.mode_hint = ttk.Label(mode_fr, style="Hint.TLabel")
        self.mode_hint.pack(anchor=W, pady=(4, 0))

        # Output format
        fmt_fr = ttk.LabelFrame(main, text="Parsed output format", padding=8)
        fmt_fr.pack(fill=X, **pad)
        self.fmt_frame = fmt_fr
        fmt_row = ttk.Frame(fmt_fr)
        fmt_row.pack(fill=X)
        self.fmt_text_rb = ttk.Radiobutton(
            fmt_row,
            text="Text  (.txt — ASN.1 Value Notation or decode summary)",
            value=self.FMT_TEXT,
            variable=self.out_format,
            command=self._on_format_change,
        )
        self.fmt_text_rb.pack(anchor=W, pady=1)
        self.fmt_json_rb = ttk.Radiobutton(
            fmt_row,
            text="JSON  (.json — structured profile summary from decoder)",
            value=self.FMT_JSON,
            variable=self.out_format,
            command=self._on_format_change,
        )
        self.fmt_json_rb.pack(anchor=W, pady=1)
        self.fmt_hex_rb = ttk.Radiobutton(
            fmt_row,
            text="Hexdump  (.hex — structured hexdump of DER)",
            value=self.FMT_HEXDUMP,
            variable=self.out_format,
            command=self._on_format_change,
        )
        self.fmt_hex_rb.pack(anchor=W, pady=1)
        self.fmt_hint = ttk.Label(fmt_fr, style="Hint.TLabel")
        self.fmt_hint.pack(anchor=W, pady=(4, 0))

        # Input
        in_fr = ttk.LabelFrame(main, text="Input file", padding=8)
        in_fr.pack(fill=X, **pad)
        row = ttk.Frame(in_fr)
        row.pack(fill=X)
        ttk.Entry(row, textvariable=self.input_path).pack(
            side=LEFT, fill=X, expand=True, padx=(0, 8)
        )
        ttk.Button(row, text="Browse…", command=self._browse_input).pack(side=LEFT)

        # Output
        out_fr = ttk.LabelFrame(main, text="Output file", padding=8)
        out_fr.pack(fill=X, **pad)
        row = ttk.Frame(out_fr)
        row.pack(fill=X)
        self.out_entry = ttk.Entry(row, textvariable=self.output_path)
        self.out_entry.pack(side=LEFT, fill=X, expand=True, padx=(0, 8))
        self.out_browse_btn = ttk.Button(row, text="Browse…", command=self._browse_output)
        self.out_browse_btn.pack(side=LEFT)
        opts = ttk.Frame(out_fr)
        opts.pack(fill=X, pady=(6, 0))
        ttk.Checkbutton(
            opts, text="Open output when done", variable=self.open_after
        ).pack(side=LEFT)
        self.verbose_chk = ttk.Checkbutton(
            opts, text="Verbose decode", variable=self.verbose_decode
        )
        self.verbose_chk.pack(side=LEFT, padx=(16, 0))

        # Actions
        act = ttk.Frame(main)
        act.pack(fill=X, **pad)
        self.run_btn = ttk.Button(
            act, text="Convert", style="Action.TButton", command=self._start_convert
        )
        self.run_btn.pack(side=LEFT)
        ttk.Button(act, text="Clear log", command=self._clear_log).pack(
            side=LEFT, padx=(8, 0)
        )
        ttk.Button(act, text="Open output folder", command=self._open_output_folder).pack(
            side=LEFT, padx=(8, 0)
        )
        ttk.Button(act, text="Open input folder", command=self._open_input_folder).pack(
            side=LEFT, padx=(8, 0)
        )

        # Log
        log_fr = ttk.LabelFrame(main, text="Log / preview", padding=8)
        log_fr.pack(fill=BOTH, expand=True, **pad)
        self.log = ScrolledText(
            log_fr,
            height=12,
            wrap="word",
            font=("Consolas", 10),
            state=NORMAL,
        )
        self.log.pack(fill=BOTH, expand=True)

        self.status = StringVar(value="Ready")
        ttk.Label(
            main, textvariable=self.status, style="Status.TLabel", relief="sunken", anchor=W
        ).pack(fill=X, pady=(4, 0))

        sr = self.sim_reader.get() or "(not found)"
        self._append_log(
            f"{APP_TITLE} v{APP_VERSION}\n"
            "1) Choose mode  2) Choose Text or JSON  3) Select profile  4) Convert\n"
            f"sim_reader: {sr}\n"
        )

    def _bind_shortcuts(self) -> None:
        self.root.bind("<Control-o>", lambda e: self._browse_input())
        self.root.bind("<Control-Return>", lambda e: self._start_convert())
        self.root.bind("<F5>", lambda e: self._start_convert())
        self.input_path.trace_add("write", lambda *_: self._on_input_changed())

    def _append_log(self, text: str) -> None:
        self.log.insert(END, text if text.endswith("\n") else text + "\n")
        self.log.see(END)

    def _clear_log(self) -> None:
        self.log.delete("1.0", END)

    def _set_status(self, msg: str) -> None:
        self.status.set(msg)

    def _set_busy(self, busy: bool) -> None:
        self._busy = busy
        self.run_btn.configure(state=DISABLED if busy else NORMAL)
        self._set_status("Working…" if busy else "Ready")

    def _format_enabled(self) -> bool:
        return self.mode.get() != self.MODE_COMPILE

    def _refresh_mode_ui(self) -> None:
        mode = self.mode.get()
        fmt = self.out_format.get()
        hints = {
            self.MODE_EXPORT: {
                self.FMT_TEXT: "DER → full ASN.1 Value Notation text (.txt) via esim export",
                self.FMT_JSON: "DER → structured JSON summary (.json) via esim decode --json",
                self.FMT_HEXDUMP: "DER → structured hexdump (.hex)",
            },
            self.MODE_COMPILE: {
                self.FMT_TEXT: "Text/ASN.1 → binary DER (.der). Output format selection is N/A.",
                self.FMT_JSON: "Text/ASN.1 → binary DER (.der). Output format selection is N/A.",
                self.FMT_HEXDUMP: "Text/ASN.1 → binary DER (.der). Output format selection is N/A.",
            },
            self.MODE_DECODE: {
                self.FMT_TEXT: "DER → human-readable decode summary (.txt)",
                self.FMT_JSON: "DER → structured JSON decode (.json)",
                self.FMT_HEXDUMP: "DER → structured hexdump (.hex)",
            },
        }
        self.mode_hint.configure(
            text=hints.get(mode, {}).get(fmt, "")
        )
        self.fmt_hint.configure(
            text=(
                "JSON is a parsed summary (ICCID, IMSI, elements, keys). "
                "Text export mode writes full editable ASN.1 Value Notation. "
                "Hexdump formats raw bytes hierarchically."
                if mode != self.MODE_COMPILE
                else "Compile always produces binary DER."
            )
        )

        state = NORMAL if self._format_enabled() else DISABLED
        self.fmt_text_rb.configure(state=state)
        self.fmt_json_rb.configure(state=state)
        self.fmt_hex_rb.configure(state=state)

        # Verbose only for decode-like paths
        if mode == self.MODE_DECODE or (
            mode == self.MODE_EXPORT and fmt == self.FMT_JSON
        ):
            self.verbose_chk.configure(state=NORMAL)
        else:
            self.verbose_chk.configure(state=DISABLED)

    def _on_mode_change(self) -> None:
        self._refresh_mode_ui()
        if self.input_path.get().strip():
            self._suggest_output()

    def _on_format_change(self) -> None:
        self._refresh_mode_ui()
        if self.input_path.get().strip():
            self._suggest_output()

    def _on_input_changed(self) -> None:
        if not self._busy and self.input_path.get().strip():
            if not self.output_path.get().strip():
                self._suggest_output()

    def _auto_mode_from_input(self) -> None:
        p = Path(self.input_path.get())
        lower = p.name.lower()
        if any(lower.endswith(ext) for ext in PROFILE_EXTS_TXT):
            self.mode.set(self.MODE_COMPILE)
        elif lower.endswith(".rename2der") or any(
            lower.endswith(ext) for ext in PROFILE_EXTS_DER
        ):
            if self.mode.get() == self.MODE_COMPILE:
                self.mode.set(self.MODE_EXPORT)
        self._refresh_mode_ui()
        self._suggest_output()

    def _suggest_output(self) -> None:
        raw = self.input_path.get().strip()
        if not raw:
            return
        p = Path(raw)
        if not p.name:
            return
        mode = self.mode.get()
        fmt = self.out_format.get()
        self.output_path.set(str(default_output_for(p, mode, fmt)))

    def _browse_sim_reader(self) -> None:
        path = filedialog.askopenfilename(
            title="Select sim_reader executable",
            filetypes=[("Executable", "*.exe"), ("All files", "*.*")],
            initialdir=str(app_dir()),
        )
        if path:
            self.sim_reader.set(path)

    def _browse_input(self) -> None:
        mode = self.mode.get()
        if mode == self.MODE_COMPILE:
            types = [
                ("ASN.1 text", "*.txt;*.asn1;*.asn"),
                ("All files", "*.*"),
            ]
        else:
            types = [
                ("DER profile", "*.der;*.rename2der;*.bin"),
                ("All files", "*.*"),
            ]
        initial = self.input_path.get().strip()
        initdir = str(Path(initial).parent) if initial else str(app_dir())
        path = filedialog.askopenfilename(
            title="Select input profile",
            filetypes=types,
            initialdir=initdir,
        )
        if path:
            self.input_path.set(path)
            self._auto_mode_from_input()
            self._suggest_output()

    def _browse_output(self) -> None:
        mode = self.mode.get()
        fmt = self.out_format.get()
        if mode == self.MODE_COMPILE:
            defaultext = ".der"
            types = [("DER profile", "*.der"), ("All files", "*.*")]
        elif fmt == self.FMT_JSON:
            defaultext = ".json"
            types = [("JSON", "*.json"), ("All files", "*.*")]
        elif fmt == self.FMT_HEXDUMP:
            defaultext = ".hex"
            types = [("Hexdump", "*.hex"), ("All files", "*.*")]
        else:
            defaultext = ".txt"
            types = [("Text", "*.txt"), ("All files", "*.*")]
        initial = self.output_path.get().strip() or self.input_path.get().strip()
        initdir = str(Path(initial).parent) if initial else str(app_dir())
        initfile = Path(initial).name if initial else ""
        # Align suggested extension with format
        if initfile and mode != self.MODE_COMPILE:
            stem = Path(initfile).stem
            if fmt == self.FMT_JSON and not initfile.lower().endswith(".json"):
                initfile = f"{stem}.json"
            if fmt == self.FMT_TEXT and not initfile.lower().endswith(".txt"):
                initfile = f"{stem}.txt"
        path = filedialog.asksaveasfilename(
            title="Select output file",
            defaultextension=defaultext,
            filetypes=types,
            initialdir=initdir,
            initialfile=initfile,
        )
        if path:
            self.output_path.set(path)

    def _open_folder(self, path_str: str) -> None:
        p = Path(path_str.strip()) if path_str.strip() else None
        if not p:
            messagebox.showwarning(APP_TITLE, "No path selected.")
            return
        folder = p if p.is_dir() else p.parent
        if not folder.is_dir():
            messagebox.showwarning(APP_TITLE, f"Folder not found:\n{folder}")
            return
        if sys.platform == "win32":
            os.startfile(folder)  # type: ignore[attr-defined]
        elif sys.platform == "darwin":
            subprocess.run(["open", str(folder)], check=False)
        else:
            subprocess.run(["xdg-open", str(folder)], check=False)

    def _open_output_folder(self) -> None:
        self._open_folder(self.output_path.get() or self.input_path.get())

    def _open_input_folder(self) -> None:
        self._open_folder(self.input_path.get())

    def _open_file(self, path: Path) -> None:
        if not path.is_file():
            return
        try:
            if sys.platform == "win32":
                os.startfile(path)  # type: ignore[attr-defined]
            elif sys.platform == "darwin":
                subprocess.run(["open", str(path)], check=False)
            else:
                subprocess.run(["xdg-open", str(path)], check=False)
        except OSError as exc:
            self._append_log(f"Could not open file: {exc}\n")

    def _start_convert(self) -> None:
        if self._busy:
            return

        # Refresh engine path (useful after rebuilds)
        if not self.sim_reader.get().strip():
            found = find_sim_reader()
            if found:
                self.sim_reader.set(str(found))

        exe = Path(self.sim_reader.get().strip()) if self.sim_reader.get().strip() else None
        if not exe or not exe.is_file():
            messagebox.showerror(
                APP_TITLE,
                "sim_reader engine not found.\n\n"
                "In the standalone build it should be bundled.\n"
                "Otherwise browse to sim_reader.exe.",
            )
            return

        inp = self.input_path.get().strip().strip('"')
        if not inp:
            messagebox.showwarning(APP_TITLE, "Please choose an input file.")
            return
        inp_path = Path(inp)
        if not inp_path.is_file():
            messagebox.showerror(APP_TITLE, f"Input file not found:\n{inp_path}")
            return

        mode = self.mode.get()
        fmt = self.out_format.get()
        out_raw = self.output_path.get().strip().strip('"')
        out_path: Path | None = Path(out_raw) if out_raw else None

        if not out_path:
            out_path = default_output_for(inp_path, mode, fmt)
            self.output_path.set(str(out_path))

        # Ensure extension matches format for parse modes
        if mode != self.MODE_COMPILE and out_path:
            if fmt == self.FMT_JSON and out_path.suffix.lower() != ".json":
                out_path = out_path.with_suffix(".json")
                self.output_path.set(str(out_path))
            if fmt == self.FMT_TEXT and out_path.suffix.lower() not in (".txt", ".asn1", ".asn"):
                out_path = out_path.with_suffix(".txt")
                self.output_path.set(str(out_path))
            if fmt == self.FMT_HEXDUMP and out_path.suffix.lower() not in (".hex", ".txt"):
                out_path = out_path.with_suffix(".hex")
                self.output_path.set(str(out_path))

        if out_path.resolve() == inp_path.resolve():
            messagebox.showerror(APP_TITLE, "Input and output paths must be different.")
            return
        try:
            out_path.parent.mkdir(parents=True, exist_ok=True)
        except OSError as exc:
            messagebox.showerror(APP_TITLE, f"Cannot create output folder:\n{exc}")
            return

        self._set_busy(True)
        self._append_log("\n" + "=" * 60 + "\n")
        self._append_log(f"Mode:   {self.MODE_LABELS[mode]}\n")
        self._append_log(f"Format: {fmt.upper()}\n")
        self._append_log(f"Input:  {inp_path}\n")
        self._append_log(f"Output: {out_path}\n")
        self._append_log(f"Engine: {exe}\n")
        self._append_log("-" * 60 + "\n")

        verbose = self.verbose_decode.get()

        def work() -> None:
            code, out, err = -1, "", ""
            try:
                if mode == self.MODE_COMPILE:
                    code, out, err = run_sim_reader(
                        exe, ["esim", "compile", str(inp_path), "-o", str(out_path)]
                    )
                elif mode == self.MODE_EXPORT and fmt == self.FMT_TEXT:
                    code, out, err = run_sim_reader(
                        exe, ["esim", "export", str(inp_path), "-o", str(out_path)]
                    )
                elif fmt == self.FMT_HEXDUMP:
                    # Hexdump
                    code, out, err = run_sim_reader(
                        exe, ["esim", "hexdump", str(inp_path), "-o", str(out_path)]
                    )
                    # output is written directly by sim_reader, we can optionally read it to show in UI
                    if code == 0 and out_path.is_file():
                        try:
                            out = out_path.read_text(encoding="utf-8", errors="replace")
                        except Exception:
                            out = f"Hexdump written to {out_path}"
                else:
                    # JSON export, or decode (text/json)
                    args = ["esim", "decode", str(inp_path)]
                    if fmt == self.FMT_JSON:
                        args.append("--json")
                    if verbose and fmt == self.FMT_TEXT:
                        args.append("--verbose")
                    code, out, err = run_sim_reader(exe, args)
                    if code == 0 and out:
                        if fmt == self.FMT_JSON:
                            payload = pretty_json_if_possible(out)
                        else:
                            payload = out if out.endswith("\n") else out + "\n"
                        out_path.write_text(payload, encoding="utf-8", errors="replace")
                        out = payload
            except Exception as exc:  # noqa: BLE001
                self.root.after(
                    0, lambda: self._on_done(-1, "", str(exc), mode, out_path)
                )
                return

            self.root.after(0, lambda: self._on_done(code, out, err, mode, out_path))

        threading.Thread(target=work, daemon=True).start()

    def _on_done(
        self,
        code: int,
        stdout: str,
        stderr: str,
        mode: str,
        out_path: Path | None,
    ) -> None:
        self._set_busy(False)
        if stdout.strip():
            # Cap huge dumps in the log view
            preview = stdout
            if len(preview) > 20000:
                preview = preview[:20000] + "\n… [truncated for display; full file saved]\n"
            self._append_log(preview if preview.endswith("\n") else preview + "\n")
        if stderr.strip():
            self._append_log(
                "[stderr]\n" + (stderr if stderr.endswith("\n") else stderr + "\n")
            )

        if code == 0:
            msg = "Conversion succeeded."
            if out_path and out_path.is_file():
                size = out_path.stat().st_size
                msg += f"\nSaved: {out_path} ({size:,} bytes)"
                self._append_log(f"OK — wrote {out_path} ({size:,} bytes)\n")
            else:
                self._append_log("OK\n")
            self._set_status("Done")
            if self.open_after.get() and out_path and out_path.is_file():
                self._open_file(out_path)
            messagebox.showinfo(APP_TITLE, msg)
        else:
            self._append_log(f"FAILED (exit code {code})\n")
            self._set_status(f"Failed (exit {code})")
            messagebox.showerror(
                APP_TITLE,
                f"Conversion failed (exit code {code}).\n\nSee the log for details.",
            )


def main() -> None:
    # High-DPI before creating Tk
    if sys.platform == "win32":
        try:
            from ctypes import windll

            try:
                windll.shcore.SetProcessDpiAwareness(2)  # per-monitor
            except Exception:
                windll.shcore.SetProcessDpiAwareness(1)
        except Exception:
            try:
                from ctypes import windll

                windll.user32.SetProcessDPIAware()
            except Exception:
                pass

    root = Tk()
    ProfileConverterApp(root)
    root.mainloop()


if __name__ == "__main__":
    main()
