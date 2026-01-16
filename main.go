package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"EXAMEN_GO/internal/config"
	"EXAMEN_GO/internal/fileops"
	"EXAMEN_GO/internal/procops"
	"EXAMEN_GO/internal/webops"
)

func main() {
	cfg := config.LoadConfig("config.txt")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== MENU PRINCIPAL ===")
		fmt.Println("1 - FileOps")
		fmt.Println("2 - WebOps (Wikipedia)")
		fmt.Println("3 - ProcOps (proccessus)")
		fmt.Println("4 - Secureops (j'ai commencé avec juste la création du fichier Json)")
		fmt.Println("0 - Quitter")
		fmt.Print("Choix : ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fileops.FileMenu(cfg)
		case "2":
			webops.WebMenu()
		case "3":
			procops.ProcMenu()
		case "0":
			fmt.Println("Fin du programme")
			return
		default:
			fmt.Println("Choix invalide")
		}
	}
}
