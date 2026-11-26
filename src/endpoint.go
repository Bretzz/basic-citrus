package main

import (
	"archive/zip"
	"basic-citrus/pkg/filesys"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func folderDataEndpoint(w http.ResponseWriter, r *http.Request) {

	// enforce method
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusBadRequest)
		return
	}

	if BASE_DIR == "" {
		http.Error(w, "Server not loaded yet", http.StatusInternalServerError)
		return
	}

	// build folder to navigate
	folder := r.URL.Query().Get("folder")
	if folder == "" {
		http.Error(w, "Missing query parameter", http.StatusBadRequest)
		return
	}
	folderPath := filepath.Join(BASE_DIR, folder)

	ko := isAboveBaseDir(folderPath)
	if ko == true {
		http.Error(w, "Invalid path provided", http.StatusBadRequest)
		return
	}

	// Get data
	data, err := getFolderData(folderPath)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// strip BASE_DIR from path
	relpath, _ := filepath.Rel(BASE_DIR, data.Path)
	data.Path = relpath

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func downloadEndpoint(w http.ResponseWriter, r *http.Request) {
	// defined for scope shenanigans
	var err error

	// enforce method
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusBadRequest)
		return
	}

	if BASE_DIR == "" {
		http.Error(w, "Server not loaded yet", http.StatusInternalServerError)
		return
	}

	// build folder to navigate
	item := r.URL.Query().Get("item")
	if item == "" {
		http.Error(w, "Missing query parameter", http.StatusBadRequest)
		return
	}
	itemPath := filepath.Join(BASE_DIR, item)

	ko := isAboveBaseDir(itemPath)
	if ko == true {
		http.Error(w, "Invalid path provided", http.StatusBadRequest)
		return
	}

	// #debug
	// fmt.Printf("Zipping '%s.zip'\nAbs path '%s'\n", item, itemPath)

	// BUILD ZIP ARCHIVE
	//-------------------

	// ITEM CHECK
	//-------------
	// Link check
	if filesys.IsLink(itemPath) == true {
		itemPath, err = filesys.FollowLink(itemPath)
		if err != nil {
			if os.IsNotExist(err) {
				http.Error(w, "Item not found", http.StatusBadRequest)
				return
			} else {
				http.Error(w, "Internal server errror", http.StatusInternalServerError)
				return
			}
		}
	}

	// #debug
	// fmt.Printf("after link summon '%s'\n", itemPath)

	// standard check
	info, err := os.Stat(itemPath)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Item not found", http.StatusBadRequest)
			return
		} else {
			http.Error(w, "Internal server errror", http.StatusInternalServerError)
			return
		}
	}

	// Set headers to prompt a file download in the browser
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.zip\"", filepath.Base(item)))

	zipWriter := zip.NewWriter(w)
	defer zipWriter.Close()

	if info.IsDir() == false {
		// FILE
		//----------
		fmt.Printf("IS-NOT-DIR!!!!\n")

		err = filesys.ZipFile(itemPath, zipWriter)
	} else {
		// FOLDER
		//-------------
		fmt.Printf("IS-DIR??????\n")

		err = filesys.ZipDir(itemPath, zipWriter)
	}

	if err != nil {
		// Log error if streaming fails mid-way
		fmt.Printf("Error zipping item %s: %v\n", item, err)
		http.Error(w, "Error zipping item", http.StatusInternalServerError)
	}
}
