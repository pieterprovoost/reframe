package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	var files []string
	
	// Get files from command line arguments (opened from Finder)
	if len(os.Args) < 2 {
		// No files passed as arguments - try to get them from Finder via AppleScript
		finderFiles, err := getFilesFromFinder()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Usage: %s <file1> [file2] [file3] ...\n", os.Args[0])
			fmt.Fprintf(os.Stderr, "Or select files in Finder and use 'Open With'\n")
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		
		if len(finderFiles) == 0 {
			fmt.Fprintf(os.Stderr, "No files found. Please select files in Finder and use 'Open With' > 'Reframe'\n")
			os.Exit(1)
		}
		
		files = finderFiles
	} else {
		files = os.Args[1:]
	}
	
	// Verify all files exist
	for _, file := range files {
		if _, err := os.Stat(file); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error: File does not exist: %s\n", file)
			os.Exit(1)
		}
	}

	firstFile := files[0]
	dir := filepath.Dir(firstFile)
	
	// Detect separators and generate R script
	rScript, err := generateRScript(files, dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to generate R script: %v\n", err)
		os.Exit(1)
	}

	// Write R script to the same directory
	rScriptPath := filepath.Join(dir, "load_dataframes.R")
	if err := os.WriteFile(rScriptPath, []byte(rScript), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to write R script: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("R script generated successfully: %s\n", rScriptPath)
}

// detectSeparator attempts to detect the separator used in a file
func detectSeparator(filePath string) (rune, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	
	// Sample up to 5 lines for better detection
	separators := map[rune]int{
		',':  0,
		'\t': 0,
		';':  0,
		'|':  0,
		' ':  0,
	}
	
	linesSampled := 0
	maxLines := 5
	
	for linesSampled < maxLines {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			break
		}
		if err == io.EOF && len(line) == 0 {
			break
		}
		
		// Skip empty lines
		if strings.TrimSpace(line) == "" {
			continue
		}
		
		// Count occurrences of common separators
		separators[','] += strings.Count(line, ",")
		separators['\t'] += strings.Count(line, "\t")
		separators[';'] += strings.Count(line, ";")
		separators['|'] += strings.Count(line, "|")
		separators[' '] += strings.Count(line, " ")
		
		linesSampled++
		
		if err == io.EOF {
			break
		}
	}

	// Find the separator with the most occurrences
	maxCount := 0
	detectedSeparator := ','
	for sep, count := range separators {
		if count > maxCount {
			maxCount = count
			detectedSeparator = sep
		}
	}

	// If no separator found, default to comma
	if maxCount == 0 {
		return ',', nil
	}

	// If space has the most but count is low, prefer other separators
	if detectedSeparator == ' ' && maxCount < 3 {
		if separators['\t'] > 0 {
			return '\t', nil
		}
		if separators[','] > 0 {
			return ',', nil
		}
		if separators[';'] > 0 {
			return ';', nil
		}
	}

	return detectedSeparator, nil
}

// getSeparatorString returns the R representation of the separator
func getSeparatorString(sep rune) string {
	switch sep {
	case ',':
		return "\",\""
	case '\t':
		return "\"\\t\""
	case ';':
		return "\";\""
	case '|':
		return "\"|\""
	case ' ':
		return "\" \""
	default:
		return fmt.Sprintf("\"%c\"", sep)
	}
}

// generateRScript creates an R script that loads all files as dataframes
func generateRScript(files []string, dir string) (string, error) {
	var script strings.Builder
	
	script.WriteString("# R script to load dataframes from text-separated files\n")
	script.WriteString("# Generated automatically\n\n")
	
	// Add library for readr if needed (optional, but helpful)
	script.WriteString("# Load required libraries\n")
	script.WriteString("if (!require(readr)) {\n")
	script.WriteString("  install.packages(\"readr\")\n")
	script.WriteString("  library(readr)\n")
	script.WriteString("}\n\n")

	for i, file := range files {
		fileName := filepath.Base(file)
		filePath := filepath.Join(dir, fileName)
		// Escape backslashes and quotes in file path for R
		filePath = strings.ReplaceAll(filePath, "\\", "\\\\")
		filePath = strings.ReplaceAll(filePath, "\"", "\\\"")
		
		// Detect separator
		separator, err := detectSeparator(file)
		if err != nil {
			return "", fmt.Errorf("error detecting separator for %s: %v", file, err)
		}
		
		separatorStr := getSeparatorString(separator)
		
		// Generate dataframe name from filename (remove extension, make valid R name)
		baseName := strings.TrimSuffix(fileName, filepath.Ext(fileName))
		dfName := sanitizeRName(baseName)
		
		// If multiple files have the same base name, add index
		if i > 0 {
			// Check if name already used
			for j := 0; j < i; j++ {
				prevFile := filepath.Base(files[j])
				prevBaseName := strings.TrimSuffix(prevFile, filepath.Ext(prevFile))
				prevDfName := sanitizeRName(prevBaseName)
				if dfName == prevDfName {
					dfName = fmt.Sprintf("%s_%d", dfName, i+1)
					break
				}
			}
		}
		
		// Write R code to load the file
		script.WriteString(fmt.Sprintf("# Load %s\n", fileName))
		script.WriteString(fmt.Sprintf("%s <- read_delim(\"%s\", delim = %s, show_col_types = FALSE)\n", dfName, filePath, separatorStr))
		script.WriteString(fmt.Sprintf("cat(\"Loaded %s with\", nrow(%s), \"rows and\", ncol(%s), \"columns\\n\")\n\n", dfName, dfName, dfName))
	}
	
	// Add summary
	script.WriteString("# Summary of loaded dataframes\n")
	script.WriteString("cat(\"\\n=== Summary ===\\n\")\n")
	script.WriteString("cat(\"Loaded dataframes:\", paste(ls(pattern = \"^[a-zA-Z]+\"), collapse = \", \"), \"\\n\")\n")
	
	return script.String(), nil
}

// sanitizeRName converts a filename to a valid R variable name
func sanitizeRName(name string) string {
	// Remove or replace invalid characters
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, ".", "_")
	
	// Remove leading numbers or special characters
	for len(name) > 0 && (name[0] < 'a' || name[0] > 'z') && (name[0] < 'A' || name[0] > 'Z') {
		name = name[1:]
	}
	
	// If empty after sanitization, use a default name
	if name == "" {
		name = "df"
	}
	
	// Ensure it starts with a letter
	if len(name) > 0 && (name[0] < 'a' || name[0] > 'z') && (name[0] < 'A' || name[0] > 'Z') {
		name = "df_" + name
	}
	
	return name
}

// getFilesFromFinder uses AppleScript to get the selected files from Finder
func getFilesFromFinder() ([]string, error) {
	// AppleScript to get selected files in Finder
	script := `
		tell application "Finder"
			set selectedItems to selection
			set fileList to {}
			repeat with itemRef in selectedItems
				try
					set itemPath to POSIX path of (itemRef as alias)
					set end of fileList to itemPath
				end try
			end repeat
			return fileList
		end tell
	`
	
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get files from Finder: %v", err)
	}
	
	// Parse the output - AppleScript returns items separated by commas and newlines
	outputStr := strings.TrimSpace(string(output))
	if outputStr == "" {
		return nil, fmt.Errorf("no files selected in Finder")
	}
	
	// Split by comma and clean up
	fileList := strings.Split(outputStr, ", ")
	var files []string
	for _, file := range fileList {
		file = strings.TrimSpace(file)
		file = strings.Trim(file, "\"")
		if file != "" {
			files = append(files, file)
		}
	}
	
	return files, nil
}

