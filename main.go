package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	var (
		sourceDir = flag.String("dir", ".", "Directory to organize")
		mode      = flag.String("mode", "extension", "Organization mode: extension, date, size")
		dryRun    = flag.Bool("dry-run", false, "Show what would be done without actually moving files")
		verbose   = flag.Bool("verbose", false, "Show detailed output")
		help      = flag.Bool("help", false, "Show help message")
	)

	flag.Usage = showUsage
	flag.Parse()

	if *help {
		showUsage()
		return
	}

	// Validate source directory
	absDir, err := filepath.Abs(*sourceDir)
	if err != nil {
		fmt.Printf("Error resolving directory path: %v\n", err)
		os.Exit(1)
	}

	if _, err := os.Stat(absDir); os.IsNotExist(err) {
		fmt.Printf("Error: Directory '%s' does not exist\n", absDir)
		os.Exit(1)
	}

	// Validate mode
	var organizeMode OrganizeMode
	switch *mode {
	case "extension", "ext":
		organizeMode = ByExtension
	case "date":
		organizeMode = ByDate
	case "size":
		organizeMode = BySize
	default:
		fmt.Printf("Error: Invalid mode '%s'. Use: extension, date, or size\n", *mode)
		os.Exit(1)
	}

	// Create organizer
	organizer := &FileOrganizer{
		SourceDir: absDir,
		Mode:      organizeMode,
		DryRun:    *dryRun,
		Verbose:   *verbose,
	}

	// Show warning for non-dry-run
	if !*dryRun {
		fmt.Printf("WARNING: This will move files in '%s'\n", absDir)
		fmt.Print("Continue? (y/N): ")
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" && response != "yes" {
			fmt.Println("Operation cancelled.")
			return
		}
	}

	// Organize files
	if err := organizer.Organize(); err != nil {
		fmt.Printf("Error organizing files: %v\n", err)
		os.Exit(1)
	}

	if *dryRun {
		fmt.Println("\nDry run completed. Use without -dry-run to actually move files.")
	} else {
		fmt.Println("\nFiles organized successfully!")
	}
}

func showUsage() {
	fmt.Println("File Organizer - Organize files by extension, date, or size")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  organizer [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -dir string       Directory to organize (default: current directory)")
	fmt.Println("  -mode string      Organization mode: extension, date, size (default: extension)")
	fmt.Println("  -dry-run          Show what would be done without moving files")
	fmt.Println("  -verbose          Show detailed output")
	fmt.Println("  -help             Show this help message")
	fmt.Println()
	fmt.Println("Organization Modes:")
	fmt.Println("  extension (ext)   Group by file extension (Images, Documents, etc.)")
	fmt.Println("  date              Group by modification date (Year/Month)")
	fmt.Println("  size              Group by file size (Tiny, Small, Medium, Large, Huge)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  organizer                           # Organize current directory by extension")
	fmt.Println("  organizer -dir /path/to/folder      # Organize specific directory")
	fmt.Println("  organizer -mode date -verbose       # Organize by date with detailed output")
	fmt.Println("  organizer -mode size -dry-run       # Preview size-based organization")
	fmt.Println("  organizer -dir Downloads -mode ext  # Organize Downloads by extension")
	fmt.Println()
	fmt.Println("File Categories (extension mode):")
	fmt.Println("  Images:      jpg, png, gif, svg, etc.")
	fmt.Println("  Videos:      mp4, avi, mkv, mov, etc.")
	fmt.Println("  Audio:       mp3, wav, flac, etc.")
	fmt.Println("  Documents:   pdf, doc, txt, xlsx, etc.")
	fmt.Println("  Archives:    zip, rar, 7z, tar, etc.")
	fmt.Println("  Executables: exe, msi, deb, etc.")
	fmt.Println("  Others:      Files that don't match above categories")
}