package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	// embed web assets
	"embed"
)

//go:embed web/*
var webFS embed.FS

// appVersion must stay in sync with repository root VERSION / CHANGELOG.md
const appVersion = "2.2.2"

func main() {
	// CLI mode (no UI): convert without browser
	cli := flag.Bool("cli", false, "run one-shot conversion without UI")
	input := flag.String("i", "", "input file")
	output := flag.String("o", "", "output file")
	mode := flag.String("mode", "export", "export|compile|decode")
	format := flag.String("format", "text", "text|json|tlv|annex")
	verbose := flag.Bool("verbose", false, "verbose decode text")
	flag.Parse()

	if *cli || (*input != "" && !hasUIIntent()) {
		if *input == "" && flag.NArg() > 0 {
			*input = flag.Arg(0)
		}
		res := convertProfile(*input, *output, *mode, *format, *verbose)
		if res.Log != "" {
			fmt.Fprint(os.Stderr, res.Log)
		}
		if !res.OK {
			fmt.Fprintln(os.Stderr, "ERROR:", res.Message)
			os.Exit(1)
		}
		fmt.Println(res.Output)
		fmt.Fprintf(os.Stderr, "OK %d bytes ICCID=%s elements=%d\n", res.Bytes, res.ICCID, res.Elements)
		return
	}

	// Optional drag-drop file as argv[1]
	startupInput := ""
	if flag.NArg() > 0 {
		startupInput = flag.Arg(0)
	}

	mux := http.NewServeMux()
	// Static assets
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		fatal(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := webFS.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]interface{}{
			"version": appVersion,
			"engine":  "sim_reader/esim (linked in-process)",
			"startupInput": startupInput,
		})
	})

	mux.HandleFunc("/api/upload", handleUpload)
	mux.HandleFunc("/api/convert", handleConvert)
	mux.HandleFunc("/api/open", handleOpen)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fatal(err)
	}
	addr := ln.Addr().String()
	url := "http://" + addr + "/"
	fmt.Fprintf(os.Stderr, "eSIM Profile Converter v%s\n", appVersion)
	fmt.Fprintf(os.Stderr, "Integrated engine listening at %s\n", url)
	fmt.Fprintf(os.Stderr, "Close this window to exit.\n")

	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = openBrowser(url)
	}()

	srv := &http.Server{Handler: mux}
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		fatal(err)
	}
}

func hasUIIntent() bool {
	// If only -cli style flags, skip UI. Default: UI when no -cli.
	for _, a := range os.Args[1:] {
		if a == "-cli" || a == "--cli" {
			return false
		}
		if strings.HasPrefix(a, "-i") || strings.HasPrefix(a, "--i") ||
			strings.HasPrefix(a, "-o") || strings.HasPrefix(a, "--o") ||
			strings.HasPrefix(a, "-mode") || strings.HasPrefix(a, "-format") {
			// still allow UI if not -cli — return true for UI unless -cli set
		}
	}
	return true
}

type convertRequest struct {
	Input     string `json:"input"`
	Output    string `json:"output"`
	Mode      string `json:"mode"`
	Format    string `json:"format"`
	Verbose   bool   `json:"verbose"`
	OpenAfter bool   `json:"openAfter"`
}

func handleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	var req convertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, ConvertResult{OK: false, Message: "bad json: " + err.Error()})
		return
	}
	res := convertProfile(req.Input, req.Output, req.Mode, req.Format, req.Verbose)
	if res.OK && req.OpenAfter && res.Output != "" {
		_ = openFolder(res.Output)
	}
	writeJSON(w, res)
}

func handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeJSON(w, map[string]interface{}{"ok": false, "message": err.Error()})
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, map[string]interface{}{"ok": false, "message": err.Error()})
		return
	}
	defer file.Close()

	dir := filepath.Join(os.TempDir(), "esim_profile_converter")
	_ = os.MkdirAll(dir, 0o755)
	// sanitize name
	name := filepath.Base(hdr.Filename)
	if name == "." || name == "" {
		name = "upload.bin"
	}
	dst := filepath.Join(dir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), name))
	out, err := os.Create(dst)
	if err != nil {
		writeJSON(w, map[string]interface{}{"ok": false, "message": err.Error()})
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		writeJSON(w, map[string]interface{}{"ok": false, "message": err.Error()})
		return
	}
	writeJSON(w, map[string]interface{}{"ok": true, "path": dst, "name": name})
}

func handleOpen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Path == "" {
		writeJSON(w, map[string]interface{}{"ok": false})
		return
	}
	err := openFolder(body.Path)
	writeJSON(w, map[string]interface{}{"ok": err == nil, "error": fmt.Sprint(err)})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func openFolder(path string) error {
	p := path
	if st, err := os.Stat(path); err == nil && !st.IsDir() {
		p = filepath.Dir(path)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", p)
	case "darwin":
		cmd = exec.Command("open", p)
	default:
		cmd = exec.Command("xdg-open", p)
	}
	return cmd.Start()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
