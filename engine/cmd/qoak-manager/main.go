package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/kayakcrasher/QuantumOak/engine/enrollment"
)

//go:embed index.html
var dashboard []byte

const address = "127.0.0.1:8790"
const origin = "http://" + address

var enrollmentLock sync.Mutex

func respond(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func openBrowser() {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", origin)
	case "darwin":
		cmd = exec.Command("open", origin)
	default:
		cmd = exec.Command("xdg-open", origin)
	}

	if err := cmd.Start(); err == nil {
		go cmd.Wait()
	}
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	root := filepath.Join(home, ".quantumoak", "grove")

	executable, err := os.Executable()
	if err != nil {
		panic(err)
	}

	initializer := filepath.Join(
		filepath.Dir(executable), "qoak-init",
	)

	if runtime.GOOS == "windows" {
		initializer += ".exe"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(dashboard)
	})

	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		_, err := os.Stat(filepath.Join(root, "config", "genesis.json"))

		respond(w, map[string]any{
			"enrolled": err == nil,
			"home":     root,
		})
	})

	mux.HandleFunc("POST /api/enroll", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != origin ||
			r.Header.Get("Content-Type") != "application/octet-stream" {
			http.Error(w, "Invalid request", 403)
			return
		}

		if !enrollmentLock.TryLock() {
			http.Error(w, "Enrollment in progress", 409)
			return
		}
		defer enrollmentLock.Unlock()

		if _, err := os.Stat(root); !os.IsNotExist(err) {
			http.Error(w, "Node directory already exists", 409)
			return
		}

		r.Body = http.MaxBytesReader(
			w, r.Body, enrollment.MaxBundleBytes,
		)

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Invalid bundle size", 400)
			return
		}

		var bundle enrollment.Bundle

		if err := json.Unmarshal(raw, &bundle); err != nil {
			http.Error(w, "Invalid bundle", 400)
			return
		}

		if err := bundle.Validate(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		f, err := os.CreateTemp("", "grove-*.qoak")
		if err != nil {
			http.Error(w, "Cannot prepare enrollment", 500)
			return
		}

		defer os.Remove(f.Name())

		_, err = f.Write(raw)
		closeErr := f.Close()

		if err != nil || closeErr != nil {
			http.Error(w, "Cannot save bundle", 500)
			return
		}

		ctx, cancel := context.WithTimeout(
			r.Context(), 60*time.Second,
		)
		defer cancel()

		cmd := exec.CommandContext(
			ctx, initializer,
			"-home", root,
			"-bundle", f.Name(),
		)

		if err := cmd.Run(); err != nil {
			http.Error(w, "Enrollment failed; inspect node directory", 500)
			return
		}

		respond(w, map[string]any{
			"enrolled": true,
			"chain":    bundle.Manifest.ChainID,
		})
	})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != address {
			http.Error(w, "Invalid host", 403)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy",
			"default-src 'none'; script-src 'unsafe-inline'; "+
				"style-src 'unsafe-inline'; connect-src 'self'; "+
				"frame-ancestors 'none'; base-uri 'none'")

		mux.ServeHTTP(w, r)
	})

	listener, err := net.Listen("tcp", address)
	if err != nil {
		panic(err)
	}

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	fmt.Println("QUANTUMOAK GROVE MANAGER")
	fmt.Println(origin)

	go openBrowser()

	if err := server.Serve(listener); err != nil {
		fmt.Println(err)
	}
}
