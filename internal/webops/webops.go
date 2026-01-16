package webops

import (
	"bufio"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// cleanText retire les références [1], [2] etc. sans regex
func cleanText(text string) string {
	var cleaned []rune
	skip := false
	for _, r := range text {
		if r == '[' {
			skip = true
			continue
		}
		if r == ']' && skip {
			skip = false
			continue
		}
		if !skip {
			cleaned = append(cleaned, r)
		}
	}
	return string(cleaned)
}

// Analyse un seul article Wikipédia
func AnalyzeSingle(article string) {
	articleURL := url.PathEscape(article)
	fullURL := "https://fr.wikipedia.org/wiki/" + articleURL

	// Création de la requête HTTP avec User-Agent
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		fmt.Println("Erreur création requête :", err)
		return
	}
	req.Header.Set("User-Agent", "darry-wilfried")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Erreur HTTP :", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Println("Erreur téléchargement :", resp.Status)
		return
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		fmt.Println("Erreur parsing HTML :", err)
		return
	}

	var content strings.Builder
	doc.Find("p").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" {
			content.WriteString(text + "\n")
		}
	})

	text := content.String()
	if text == "" {
		fmt.Println("Aucun contenu récupéré pour :", article)
		return
	}

	text = cleanText(text)

	// Analyse simple
	lines := strings.Split(text, "\n")
	wordCount := len(strings.Fields(text))
	paraCount := len(lines)
	sentenceCount := len(strings.Split(text, "."))

	// Création du dossier out si nécessaire
	os.MkdirAll("out", os.ModePerm)

	// Écriture du fichier
	filename := "out/wiki_" + article + ".txt"
	f, err := os.Create(filename)
	if err != nil {
		fmt.Println("Erreur création fichier :", err)
		return
	}
	defer f.Close()

	f.WriteString(fmt.Sprintf("ARTICLE : %s\nURL : %s\n\n", article, fullURL))
	f.WriteString(fmt.Sprintf("Nombre de paragraphes : %d\n", paraCount))
	f.WriteString(fmt.Sprintf("Nombre de phrases : %d\n", sentenceCount))
	f.WriteString(fmt.Sprintf("Nombre de mots : %d\n\n", wordCount))
	f.WriteString(text)

	fmt.Println("Analyse terminée :", filename)
	fmt.Printf("- Paragraphes : %d, Phrases : %d, Mots : %d\n", paraCount, sentenceCount, wordCount)
}

// Menu WebOps pour analyser un ou plusieurs articles
func WebMenu() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n===== MENU WEBOPS =====")
		fmt.Println("1 - Analyser un article")
		fmt.Println("2 - Analyser plusieurs articles (séparés par des virgules)")
		fmt.Println("0 - Retour menu principal")
		fmt.Print("Choix : ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Nom de l'article Wikipédia : ")
			article, _ := reader.ReadString('\n')
			article = strings.TrimSpace(article)
			if article != "" {
				AnalyzeSingle(article)
			}
		case "2":
			fmt.Print("Articles (séparés par une virgule) : ")
			line, _ := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			if line != "" {
				articles := strings.Split(line, ",")
				for _, art := range articles {
					art = strings.TrimSpace(art)
					if art != "" {
						AnalyzeSingle(art)
					}
				}
			}
		case "0":
			return
		default:
			fmt.Println("Choix invalide, réessayez.")
		}
	}
}
