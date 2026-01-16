package procops

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// --- UTILITAIRES --- //

// Demande une entrée utilisateur
func askInput(prompt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// --- LISTE DES PROCESSUS --- //
func listProcesses() {
	topNStr := askInput("Combien de processus afficher (top N, 0 = tous) ? ")
	topN, _ := strconv.Atoi(topNStr)

	fmt.Println("\n--- Liste des processus ---")

	if runtime.GOOS == "windows" {
		cmd := exec.Command("tasklist", "/FO", "CSV")
		output, err := cmd.Output()
		if err != nil {
			fmt.Println("Erreur : impossible de lister les processus :", err)
			return
		}
		r := csv.NewReader(strings.NewReader(string(output)))
		records, _ := r.ReadAll()
		count := 0
		for i, rec := range records {
			if i == 0 {
				fmt.Printf("%-8s %-30s\n", rec[1], rec[0]) // PID + Nom
			} else {
				fmt.Printf("%-8s %-30s\n", rec[1], rec[0])
				count++
				if topN > 0 && count >= topN {
					break
				}
			}
		}
	} else { // macOS / Unix
		cmd := exec.Command("ps", "-Ao", "pid,comm")
		output, err := cmd.Output()
		if err != nil {
			fmt.Println("Erreur : impossible de lister les processus :", err)
			return
		}
		lines := strings.Split(string(output), "\n")
		count := 0
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			fmt.Println(line)
			count++
			if topN > 0 && count >= topN {
				break
			}
		}
	}
}

// --- FILTRAGE PROCESSUS --- //
func filterProcesses() {
	keyword := askInput("Mot-clé pour filtrer les processus : ")

	fmt.Println("\n--- Processus filtrés ---")
	if runtime.GOOS == "windows" {
		cmd := exec.Command("tasklist", "/FO", "CSV")
		output, _ := cmd.Output()
		r := csv.NewReader(strings.NewReader(string(output)))
		records, _ := r.ReadAll()
		for i, rec := range records {
			if i == 0 {
				continue
			}
			name := rec[0]
			pid := rec[1]
			if strings.Contains(strings.ToLower(name), strings.ToLower(keyword)) {
				fmt.Printf("PID: %s | Nom: %s\n", pid, name)
			}
		}
	} else { // macOS
		cmd := exec.Command("ps", "-Ao", "pid,comm")
		output, _ := cmd.Output()
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(strings.ToLower(line), strings.ToLower(keyword)) {
				fmt.Println(line)
			}
		}
	}
}

// --- KILL SECURISE --- //
func killProcess() {
	pidStr := askInput("Entrez le PID du processus à tuer : ")
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		fmt.Println("PID invalide.")
		return
	}

	// Confirmation explicite
	confirm := askInput(fmt.Sprintf("Voulez-vous vraiment tuer le processus %d ? (yes/no) : ", pid))
	if strings.ToLower(confirm) != "yes" {
		fmt.Println("Annulé.")
		return
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("taskkill", "/PID", pidStr, "/T")
	} else { // macOS
		cmd = exec.Command("kill", pidStr)
	}

	err = cmd.Run()
	if err != nil {
		fmt.Println("Erreur lors de l'exécution :", err)
	} else {
		fmt.Println("Processus", pid, "tué avec succès.")
	}
}

// --- MENU PRINCIPAL PROCOPS --- //
func ProcMenu() {
	for {
		fmt.Println("\n===== MENU PROCESSOPS =====")
		fmt.Println("1 - Lister les processus (top N)")
		fmt.Println("2 - Rechercher / filtrer un processus")
		fmt.Println("3 - Kill sécurisé")
		fmt.Println("0 - Retour menu principal")
		choice := askInput("Choix : ")

		switch choice {
		case "1":
			listProcesses()
		case "2":
			filterProcesses()
		case "3":
			killProcess()
		case "0":
			return
		default:
			fmt.Println("Choix invalide, réessayez.")
		}
	}
}
