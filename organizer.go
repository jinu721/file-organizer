package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type OrganizeMode string

const (
	ByExtension OrganizeMode = "extension"
	ByDate      OrganizeMode = "date"
	BySize      OrganizeMode = "size"
)

type FileOrganizer struct {
	SourceDir string
	Mode      OrganizeMode
	DryRun    bool
	Verbose   bool
}

var extensionCategories = map[string]string{
	".jpg":  "Images",
	".jpeg": "Images",
	".png":  "Images",
	".gif":  "Images",
	".bmp":  "Images",
	".svg":  "Images",
	".webp": "Images",
	".mp4":  "Videos",
	".avi":  "Videos",
	".mkv":  "Videos",
	".mov":  "Videos",
	".wmv":  "Videos",
	".flv":  "Videos",
	".webm": "Videos",
	".mp3":  "Audio",
	".wav":  "Audio",
	".flac": "Audio",
	".aac":  "Audio",
	".ogg":  "Audio",
	".wma":  "Audio",
	".pdf":  "Documents",
	".doc":  "Documents",
	".docx": "Documents",
	".txt":  "Documents",
	".rtf":  "Documents",
	".odt":  "Documents",
	".xls":  "Documents",
	".xlsx": "Documents",
	".ppt":  "Documents",
	".pptx": "Documents",
	".zip":  "Archives",
	".rar":  "Archives",
	".7z":   "Archives",
	".tar":  "Archives",
	".gz":   "Archives",
	".bz2":  "Archives",
	".exe":  "Executables",
	".msi":  "Executables",
	".deb":  "Executables",
	".rpm":  "Executables",
	".dmg":  "Executables",
}

func (fo *FileOrganizer) organizeByExtension() error {
	return filepath.Walk(fo.SourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || path == fo.SourceDir {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(info.Name()))
		if ext == "" {
			ext = "no-extension"
		}

		category, exists := extensionCategories[ext]
		if !exists {
			category = "Others"
		}

		return fo.moveFile(path, category, info)
	})
}

func (fo *FileOrganizer) organizeByDate() error {
	return filepath.Walk(fo.SourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || path == fo.SourceDir {
			return nil
		}

		year := info.ModTime().Year()
		month := info.ModTime().Format("01-January")
		category := fmt.Sprintf("%d/%s", year, month)

		return fo.moveFile(path, category, info)
	})
}

func (fo *FileOrganizer) organizeBySize() error {
	return filepath.Walk(fo.SourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || path == fo.SourceDir {
			return nil
		}

		var category string
		size := info.Size()

		switch {
		case size < 1024: // < 1KB
			category = "Tiny (< 1KB)"
		case size < 1024*1024: // < 1MB
			category = "Small (< 1MB)"
		case size < 10*1024*1024: // < 10MB
			category = "Medium (< 10MB)"
		case size < 100*1024*1024: // < 100MB
			category = "Large (< 100MB)"
		default:
			category = "Huge (>= 100MB)"
		}

		return fo.moveFile(path, category, info)
	})
}

func (fo *FileOrganizer) moveFile(sourcePath, category string, info os.FileInfo) error {
	// Create safe directory name
	safeCategory := strings.ReplaceAll(category, "/", string(os.PathSeparator))
	targetDir := filepath.Join(fo.SourceDir, safeCategory)
	targetPath := filepath.Join(targetDir, info.Name())

	if fo.Verbose {
		fmt.Printf("Moving: %s -> %s\n", sourcePath, targetPath)
	}

	if fo.DryRun {
		return nil
	}

	// Create target directory if it doesn't exist
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %v", targetDir, err)
	}

	// Handle file name conflicts
	if _, err := os.Stat(targetPath); err == nil {
		targetPath = fo.generateUniqueFileName(targetPath)
	}

	// Move the file
	if err := os.Rename(sourcePath, targetPath); err != nil {
		return fmt.Errorf("failed to move %s to %s: %v", sourcePath, targetPath, err)
	}

	return nil
}

func (fo *FileOrganizer) generateUniqueFileName(path string) string {
	dir := filepath.Dir(path)
	name := filepath.Base(path)
	ext := filepath.Ext(name)
	nameWithoutExt := strings.TrimSuffix(name, ext)

	counter := 1
	for {
		newName := fmt.Sprintf("%s_%d%s", nameWithoutExt, counter, ext)
		newPath := filepath.Join(dir, newName)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
		counter++
	}
}

func (fo *FileOrganizer) Organize() error {
	if fo.Verbose {
		fmt.Printf("Organizing files in: %s\n", fo.SourceDir)
		fmt.Printf("Mode: %s\n", fo.Mode)
		if fo.DryRun {
			fmt.Println("DRY RUN - No files will be moved")
		}
		fmt.Println()
	}

	switch fo.Mode {
	case ByExtension:
		return fo.organizeByExtension()
	case ByDate:
		return fo.organizeByDate()
	case BySize:
		return fo.organizeBySize()
	default:
		return fmt.Errorf("unknown organize mode: %s", fo.Mode)
	}
}