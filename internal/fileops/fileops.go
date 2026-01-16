package fileops

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"EXAMEN_GO/internal/config"
)

// Menu principal FileOps
func FileMenu(cfg config.Config) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n------------------------- FILE_OPS -------------------------")
		fmt.Println("a - Analyse fichier unique")
		fmt.Println("b - Analyse multi-fichiers")
		fmt.Println("q - Retour menu principal")
		fmt.Print("Choix : ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(strings.ToUpper(choice))

		switch choice {
		case "A":
			AnalyzeSingleFileMenu(cfg)
		case "B":
			BatchAnalyzeMenu(cfg)
		case "Q":
			return
		default:
			fmt.Println("Choix invalide")
		}
	}
}

// Choix A - Fichier unique
func AnalyzeSingleFileMenu(cfg config.Config) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Chemin du fichier (laisser vide pour défaut) : ")
	path, _ := reader.ReadString('\n')
	path = strings.TrimSpace(path)
	if path == "" {
		path = cfg.DefaultFile
	}

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Fichier introuvable :", path)
		return
	}
	defer file.Close()

	info, _ := file.Stat()
	if info.IsDir() {
		fmt.Println("Erreur : c'est un répertoire !")
		return
	}

	scanner := bufio.NewScanner(file)
	lines := []string{}
	wordCount := 0
	totalLetters := 0

	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)

		words := strings.Fields(line)
		for _, w := range words {
			if !isNumeric(w) {
				wordCount++
				totalLetters += len(w)
			}
		}
	}

	fmt.Printf("\n--- [RÉSULTAT FICHIER UNIQUE] ---\n")
	fmt.Printf("Fichier : %s\nTaille : %d bytes\nDernière modif : %s\nNombre de lignes : %d\n",
		filepath.Base(path), info.Size(), info.ModTime().Format(time.RFC3339), len(lines))
	if wordCount > 0 {
		fmt.Printf("Nb mots (non-num) : %d\nLongueur moyenne : %.2f\n", wordCount, float64(totalLetters)/float64(wordCount))
	}

	// Mot-clé filtrage
	fmt.Print("Entrez un mot-clé pour filtrer : ")
	keyword, _ := reader.ReadString('\n')
	keyword = strings.TrimSpace(keyword)

	os.MkdirAll(cfg.OutDir, 0755)

	filteredPath := filepath.Join(cfg.OutDir, "filtered.txt")
	filteredNotPath := filepath.Join(cfg.OutDir, "filtered_not.txt")

	filteredFile, _ := os.Create(filteredPath)
	filteredNotFile, _ := os.Create(filteredNotPath)

	countWithKeyword := 0
	for _, l := range lines {
		if strings.Contains(l, keyword) {
			filteredFile.WriteString(l + "\n")
			countWithKeyword++
		} else {
			filteredNotFile.WriteString(l + "\n")
		}
	}
	filteredFile.Close()
	filteredNotFile.Close()
	fmt.Printf("Lignes contenant '%s' : %d\n", keyword, countWithKeyword)
	fmt.Println("Fichiers filtrés générés :", filteredPath, "et", filteredNotPath)

	// Head / Tail
	writeHeadTail(lines, cfg)
}

// Head / Tail helper
func writeHeadTail(lines []string, cfg config.Config) {
	n := 5
	if len(lines) < 5 {
		n = len(lines)
	}

	headFile := filepath.Join(cfg.OutDir, "head.txt")
	tailFile := filepath.Join(cfg.OutDir, "tail.txt")

	head, _ := os.Create(headFile)
	tail, _ := os.Create(tailFile)
	defer head.Close()
	defer tail.Close()

	for i := 0; i < n; i++ {
		head.WriteString(lines[i] + "\n")
	}
	for i := len(lines) - n; i < len(lines); i++ {
		tail.WriteString(lines[i] + "\n")
	}

	fmt.Println("Head écrit dans :", headFile)
	fmt.Println("Tail écrit dans :", tailFile)
}

// Choix B - Multi-fichiers
func BatchAnalyzeMenu(cfg config.Config) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Répertoire à analyser (laisser vide pour défaut) : ")
	dir, _ := reader.ReadString('\n')
	dir = strings.TrimSpace(dir)
	if dir == "" {
		dir = cfg.BaseDir
	}

	pattern := filepath.Join(dir, "*"+cfg.DefaultExt)
	files, _ := filepath.Glob(pattern)
	if len(files) == 0 {
		fmt.Println("Aucun fichier trouvé dans", dir)
		return
	}

	os.MkdirAll(cfg.OutDir, 0755)

	reportFile := filepath.Join(cfg.OutDir, "report.txt")
	indexFile := filepath.Join(cfg.OutDir, "index.txt")
	mergedFile := filepath.Join(cfg.OutDir, "merged.txt")

	report, _ := os.Create(reportFile)
	index, _ := os.Create(indexFile)
	merged, _ := os.Create(mergedFile)

	defer report.Close()
	defer index.Close()
	defer merged.Close()

	for _, f := range files {
		content, _ := os.ReadFile(f)
		info, _ := os.Stat(f)

		// Rapport
		report.WriteString(fmt.Sprintf("=== %s ===\n%s\n\n", filepath.Base(f), string(content)))

		// Index
		index.WriteString(fmt.Sprintf("%s | Taille: %d | Modif: %s\n", f, info.Size(), info.ModTime().Format(time.RFC3339)))

		// Fusion
		merged.Write(content)
		merged.WriteString("\n")
	}

	fmt.Println("Batch terminé :")
	fmt.Println("- Rapport :", reportFile)
	fmt.Println("- Index :", indexFile)
	fmt.Println("- Fusion :", mergedFile)
}

// Vérifie si le mot est numérique
func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
