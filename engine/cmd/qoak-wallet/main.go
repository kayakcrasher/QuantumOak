package main

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	qrcode "github.com/skip2/go-qrcode"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/kayakcrasher/QuantumOak/engine/wallet"
)

//go:embed index.html
var page []byte

const host = "127.0.0.1:8787"

func main() {
	rpc := flag.String(
		"rpc", "http://127.0.0.1:26657",
		"Trusted QuantumOak node RPC",
	)
	flag.Parse()

	path, err := wallet.DefaultWalletPath()
	if err != nil {
		log.Print(err)
		return
	}

	var mu sync.Mutex

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/balance", balanceHandler(*rpc))

	mux.HandleFunc("GET /", func(
		w http.ResponseWriter, r *http.Request,
	) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})

	mux.HandleFunc("POST /api/wallet", func(
		w http.ResponseWriter, r *http.Request,
	) {
		if r.Header.Get("Origin") != "http://"+host ||
			r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Forbidden", 403)
			return
		}

		if !mu.TryLock() {
			http.Error(w, "Wallet busy", 429)
			return
		}
		defer mu.Unlock()

		var req struct {
			Action   string `json:"action"`
			Password string `json:"password"`
			Phrase   string `json:"phrase"`
		}

		r.Body = http.MaxBytesReader(w, r.Body, 8192)

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", 400)
			return
		}

		password := []byte(req.Password)
		defer clear(password)

		var identity wallet.PublicIdentity
		var err error

		switch req.Action {
		case "generate":
			phrase, err := wallet.GenerateMnemonic()
			if err != nil {
				http.Error(w, "Generation failed", 500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"phrase": phrase,
			})
			return
		case "create", "restore":
			identity, err = wallet.CreateMnemonicWallet(
				path, req.Phrase, password,
			)
		case "unlock":
			_, identity, err = wallet.UnlockWallet(path, password)
		default:
			http.Error(w, "Unknown action", 400)
			return
		}

		if err != nil {
			http.Error(w, "Wallet operation failed. Check password or existing wallet.", 400)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		png, err := qrcode.Encode(
			identity.Address, qrcode.Medium, 256,
		)
		if err != nil {
			http.Error(w, "QR generation failed", 500)
			return
		}

		json.NewEncoder(w).Encode(struct {
			wallet.PublicIdentity
			QR string `json:"qr"`
		}{
			PublicIdentity: identity,
			QR:             base64.StdEncoding.EncodeToString(png),
		})
	})

	handler := http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request,
	) {
		if r.Host != host {
			http.Error(w, "Forbidden", 403)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy",
			"default-src 'none'; img-src data:; script-src 'unsafe-inline'; "+
				"style-src 'unsafe-inline'; connect-src 'self'; "+
				"frame-ancestors 'none'; base-uri 'none'; form-action 'none'")

		mux.ServeHTTP(w, r)
	})

	server := &http.Server{
		Addr:              host,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    8192,
	}

	fmt.Println("QuantumOak Wallet")
	fmt.Println("http://" + host)
	log.Print(server.ListenAndServe())
}
