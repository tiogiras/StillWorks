package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/shorbank/stillworks/backend/database"
	"github.com/shorbank/stillworks/backend/pipeline"
)

//go:embed frontend/dist/*
var frontendAssets embed.FS

var (
	currentUnityPath string
	pathMutex        sync.Mutex
)

// openBrowser öffnet die UI automatisch im Standardbrowser
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("Fehler beim Öffnen des Browsers: %v", err)
	}
}

func main() {
	// 1. Datenbank initialisieren (Erstellt stillworks.db & Tabellen)
	database.InitDB()

	// 2. Unity-Pfad Automatik-Suche (beim Start)
	currentUnityPath = pipeline.FindUnity()

	// 3. Hintergrund-Worker: Alle 60 Minuten nach neuen Unity-Versionen suchen
	go func() {
		log.Println("Watcher gestartet: Prüfe stündlich auf Unity Releases...")
		for {
			pipeline.CheckForNewReleases()
			time.Sleep(60 * time.Minute)
		}
	}()

	// Frontend-Dateisystem vorbereiten
	publicFS, _ := fs.Sub(frontendAssets, "frontend/dist")

	// --- API ENDPUNKTE ---

	// API: Status & Aktueller Pfad
	http.HandleFunc("/api/system-info", func(w http.ResponseWriter, r *http.Request) {
		pathMutex.Lock()
		defer pathMutex.Unlock()
		json.NewEncoder(w).Encode(map[string]string{
			"unity_path": currentUnityPath,
			"os":         runtime.GOOS,
		})
	})

	// API: Scanne Oberordner nach lokalen Installationen
	http.HandleFunc("/api/scan", func(w http.ResponseWriter, r *http.Request) {
		root := r.URL.Query().Get("path")
		if root == "" {
			http.Error(w, "Pfad fehlt", 400)
			return
		}
		results := pipeline.ScanForInstallations(root)
		json.NewEncoder(w).Encode(results)
	})

	// API: Setze eine spezifische EXE als Aktiv
	http.HandleFunc("/api/set-active", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Ungültiger Input", 400)
			return
		}
		pathMutex.Lock()
		currentUnityPath = input.Path
		pathMutex.Unlock()
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API: Liste der gefundenen Unity Releases aus der Datenbank abrufen
	http.HandleFunc("/api/releases", func(w http.ResponseWriter, r *http.Request) {
		var releases []database.UnityRelease
		database.DB.Order("id desc").Limit(10).Find(&releases)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(releases)
	})

	// API: Manuellen Suchlauf nach neuen Releases triggern
	http.HandleFunc("/api/check-now", func(w http.ResponseWriter, r *http.Request) {
		pipeline.CheckForNewReleases()
		w.Write([]byte(`{"status":"check triggered"}`))
	})

	// --- NEU: SETTINGS API (Discord) ---

	// API: Discord Webhook speichern
	http.HandleFunc("/api/settings/discord", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Nur POST erlaubt", 405)
			return
		}
		var input struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Ungültiger Input", 400)
			return
		}

		// Speichern oder Updaten in der Datenbank
		err := database.DB.Save(&database.Setting{Key: "discord_webhook", Value: input.URL}).Error
		if err != nil {
			http.Error(w, "Fehler beim Speichern", 500)
			return
		}
		w.Write([]byte(`{"status":"saved"}`))
	})

	// API: Aktuellen Discord Webhook abrufen
	http.HandleFunc("/api/settings/discord/get", func(w http.ResponseWriter, r *http.Request) {
		var setting database.Setting
		database.DB.Where("key = ?", "discord_webhook").First(&setting)
		// Falls nichts gefunden wird, ist setting.Value einfach leer
		json.NewEncoder(w).Encode(map[string]string{"url": setting.Value})
	})

	// --- ECHTZEIT (WebSocket) ---

	// WebSocket Endpunkt für Push-Benachrichtigungen
	http.HandleFunc("/ws", pipeline.HandleConnections)

	// --- STATISCHE DATEIEN ---

	// Frontend servieren
	http.Handle("/", http.FileServer(http.FS(publicFS)))

	// --- SERVER START ---

	url := "http://localhost:8080"
	log.Printf("Stillworks gestartet auf %s", url)

	// Browser-Autostart nur auf Desktop-Systemen
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		openBrowser(url)
	}

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server konnte nicht gestartet werden: ", err)
	}
}
