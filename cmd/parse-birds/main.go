// Usage: go run ./cmd/parse-birds [MyEBirdData.csv]
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

type birdEntry struct {
	CommonName     string  `json:"commonName"`
	ScientificName string  `json:"scientificName"`
	Date           string  `json:"date"`
	Location       string  `json:"location"`
	State          string  `json:"state"`
	Photo          *string `json:"photo"`
	Summary        *string `json:"summary"`
	WikiURL        *string `json:"wikiUrl"`
}

func main() {
	csvPath := "MyEBirdData.csv"
	if len(os.Args) > 1 {
		csvPath = os.Args[1]
	}
	outPath := "ui/data/birds.json"

	f, err := os.Open(csvPath)
	if err != nil {
		fatal(err)
	}
	defer f.Close()

	rows, err := readCSV(f)
	if err != nil {
		fatal(err)
	}
	if len(rows) < 1 {
		fatal(fmt.Errorf("empty CSV"))
	}
	headers := rows[0]
	idx := func(name string) int {
		for i, h := range headers {
			if strings.TrimSpace(h) == name {
				return i
			}
		}
		return -1
	}

	seen := map[string]bool{}
	var birds []birdEntry
	for _, cols := range rows[1:] {
		get := func(name string) string {
			if i := idx(name); i >= 0 && i < len(cols) {
				return strings.TrimSpace(cols[i])
			}
			return ""
		}
		commonName := get("Common Name")
		if commonName == "" || seen[commonName] {
			continue
		}
		seen[commonName] = true
		birds = append(birds, birdEntry{
			CommonName:     commonName,
			ScientificName: get("Scientific Name"),
			Date:           get("Date"),
			Location:       get("Location"),
			State:          get("State/Province"),
		})
	}
	sort.Slice(birds, func(i, j int) bool {
		return strings.ToLower(birds[i].CommonName) < strings.ToLower(birds[j].CommonName)
	})

	fmt.Printf("Fetching iNaturalist data for %d species...\n", len(birds))
	client := &http.Client{Timeout: 15 * time.Second}
	for i := range birds {
		bird := &birds[i]
		apiURL := "https://api.inaturalist.org/v1/taxa?q=" + urlQueryEscape(bird.CommonName) + "&rank=species&per_page=1"
		res, err := client.Get(apiURL)
		if err == nil && res.StatusCode >= 200 && res.StatusCode < 300 {
			var data struct {
				Results []struct {
					DefaultPhoto struct {
						MediumURL string `json:"medium_url"`
					} `json:"default_photo"`
					WikipediaSummary *string `json:"wikipedia_summary"`
					WikipediaURL     *string `json:"wikipedia_url"`
				} `json:"results"`
			}
			if err := json.NewDecoder(res.Body).Decode(&data); err == nil && len(data.Results) > 0 {
				taxon := data.Results[0]
				if taxon.DefaultPhoto.MediumURL != "" {
					photo := taxon.DefaultPhoto.MediumURL
					bird.Photo = &photo
				}
				if taxon.WikipediaSummary != nil {
					summary := trimSummary(*taxon.WikipediaSummary, 220)
					bird.Summary = &summary
				}
				bird.WikiURL = taxon.WikipediaURL
			}
		} else if err != nil {
			fmt.Printf("  Failed to fetch %s: %v\n", bird.CommonName, err)
		}
		res.Body.Close()
		mark := "✗"
		if bird.Photo != nil {
			mark = "✓"
		}
		fmt.Printf("  %s %s\n", mark, bird.CommonName)
		time.Sleep(100 * time.Millisecond)
	}

	b, err := json.MarshalIndent(birds, "", "  ")
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(outPath, append(b, '\n'), 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("\nWrote %d species to %s\n", len(birds), outPath)
}

func readCSV(r io.Reader) ([][]string, error) {
	return csv.NewReader(r).ReadAll()
}

// trimSummary cuts at max runes on a word boundary with an ellipsis.
func trimSummary(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	cut := string(runes[:max])
	if i := strings.LastIndexAny(cut, " \t"); i > 0 {
		cut = cut[:i]
	}
	return cut + "…"
}

func urlQueryEscape(s string) string {
	repl := strings.NewReplacer(" ", "%20", `"`, "%22", "#", "%23", "&", "%26")
	return repl.Replace(s)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
