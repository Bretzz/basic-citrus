package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var BASE_DIR string

func loadBaseDir() error {
	if len(os.Args) == 1 {
		path, err := os.Getwd()
		if err != nil {
			return err
		}
		BASE_DIR = path
	} else {
		BASE_DIR = os.Args[1]
	}

	if path.IsAbs(BASE_DIR) == false {
		return fmt.Errorf("Absolute path expected")
	}

	return nil
}

// check if the provided path is above the BASIC_DIR
func isAboveBaseDir(check string) bool {

	// only abs paths
	if path.IsAbs(check) == false {
		return true
	}

	// check path starts with BASE_DIR
	if strings.HasPrefix(check, BASE_DIR) == false {
		return true
	}

	// Strip the part that is not BASE_DIR and check if there is ../
	relative, err := filepath.Rel(BASE_DIR, check)
	if err != nil {
		// fmt.Println(err)
		return true
	}
	// fmt.Println(relative)
	if strings.Contains(relative, "..") {
		return true
	}
	return false
}

type FileData struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type FolderData struct {
	Path    string     `json:"path"`
	Subdirs []string   `json:"subdirs"`
	Files   []FileData `json:"files"`
	Size    int64      `json:"size"`
}

// Returns a FolderData struct, exportable as json
func getFolderData(folder string) (FolderData, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return FolderData{}, fmt.Errorf("failed to read directory: %w", err)
	}

	var data FolderData
	data.Path = folder

	for _, entry := range entries {

		info, err := entry.Info()
		if err != nil {
			// Skip files where metadata cannot be retrieved (or handle error as needed)
			continue
		}

		// Increment size
		data.Size += info.Size()

		// Store name
		if entry.IsDir() {
			data.Subdirs = append(data.Subdirs, entry.Name())
		} else {
			data.Files = append(data.Files, FileData{Name: entry.Name(), Size: info.Size()})
		}

	}

	return data, nil
}

type SpaHandler struct {
	staticPath string
	indexFile  string
}

func (h SpaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Join public path with the requested URL path
	path := filepath.Join(h.staticPath, r.URL.Path)

	// Check if the file exists or is a directory
	fi, err := os.Stat(path)
	if os.IsNotExist(err) || fi.IsDir() {
		// File not found, serve index.html for Vue Router
		http.ServeFile(w, r, filepath.Join(h.staticPath, h.indexFile))
		return
	}

	if err != nil {
		// If there was another error (e.g., permissions), return 500
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Otherwise, serve the actual file (JS, CSS, images, etc.)
	http.FileServer(http.Dir(h.staticPath)).ServeHTTP(w, r)
}

func main() {
	fmt.Printf("Hello World\n")

	// Load directory to serve
	err := loadBaseDir()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// GET JSON METADATA
	/* expected query folder=/abs/path/to/folder
	The path will be aboslute starting from BASE_DIR */
	mux.HandleFunc("GET /view", folderDataEndpoint)

	// DOWNLOAD FILES/FOLDERS
	/* expected query item=/abs/path/to/item */
	mux.HandleFunc("GET /download", downloadEndpoint)

	// Handle SPA behaviour
	spa := SpaHandler{staticPath: "./public", indexFile: "index.html"}
	mux.Handle("/", spa)

	log.Println("basic-citrus listening on port 8080...")
	// log.Fatal(http.ListenAndServe(":8080", logRequest(mux)))
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// Logging and enabling CORS
func enableCors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func logRequest(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s\n", r.RemoteAddr, r.Method, r.URL)
		enableCors(w)
		handler.ServeHTTP(w, r)
	})
}
