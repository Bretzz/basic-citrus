package filesys

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func IsLink(path string) bool {
	// Link check
	linfo, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		} else {
			return false
		}
	}
	if linfo.Mode()&os.ModeSymlink != 0 {
		return true
	}
	return false
}

func FollowLink(path string) (string, error) {
	linkPath, err := os.Readlink(path)
	if err != nil {
		return "<3", err
	}

	return linkPath, nil
}

func ZipFile(path string, zipWriter *zip.Writer) error {

	// #debug
	fmt.Printf("ZipFile: '%s'\n", path)

	// Create file entry inside zip
	writer, err := zipWriter.Create(filepath.Base(path))
	if err != nil {
		return err
	}

	// Ignoring symlinks
	if IsLink(path) == true {
		return nil
	}

	fileToZip, err := os.Open(path)
	if err != nil {
		return err
	}
	defer fileToZip.Close()

	_, err = io.Copy(writer, fileToZip)
	if err != nil {
		return err
	}

	return nil
}

func ZipDir(path string, zipWriter *zip.Writer) error {
	err := filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		// #debug
		// fmt.Printf("starting error: %s\n", err)
		if err != nil {
			return err
		}

		// #debug
		// fmt.Printf("walking '%s'...\n", path)

		// Ignoring symlinks
		if IsLink(path) == true {
			return nil
		}

		// Skip directories themselves (files inside them will be added)
		if info.IsDir() {
			return nil
		}

		// #debug
		// fmt.Printf("(not a Dir btw)\n")

		// Adding file to zip
		err = ZipFile(path, zipWriter)
		if err != nil {
			return err
		}

		return err
	})

	return err
}
