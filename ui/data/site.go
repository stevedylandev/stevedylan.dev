package data

import (
	"embed"
	"encoding/json"
)

//go:embed birds.json projects.json
var dataFS embed.FS

type BirdEntry struct {
	CommonName     string  `json:"commonName"`
	ScientificName string  `json:"scientificName"`
	Date           string  `json:"date"`
	Location       string  `json:"location"`
	State          string  `json:"state"`
	Photo          *string `json:"photo"`
	Summary        *string `json:"summary"`
	WikiURL        *string `json:"wikiUrl"`
}

type ProjectItem struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Image       string   `json:"image"`
	Link        string   `json:"link"`
	Tags        []string `json:"tags"`
}

var (
	// Birds is the birding life list.
	Birds []BirdEntry
	// Projects is the project list, in file order.
	Projects []ProjectItem
)

func init() {
	b, err := dataFS.ReadFile("birds.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(b, &Birds); err != nil {
		panic(err)
	}
	p, err := dataFS.ReadFile("projects.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(p, &Projects); err != nil {
		panic(err)
	}
}

type RSSFeed struct {
	Name        string
	Href        string
	Description string
}

var RSSFeeds = []RSSFeed{
	{Name: "Blog Posts", Href: "/rss.xml", Description: "Long-form writing and notes from this site."},
	{Name: "Now Page Updates", Href: "https://posts.stevedylan.dev/feed.xml", Description: "Micro blog format from posts.stevedylan.dev"},
	{Name: "Photos", Href: "https://steve.photo/rss.xml", Description: "New photos posted to steve.photo."},
	{Name: "Wine Log", Href: "https://cellar.stevedylan.dev/feed.xml", Description: "Wines I've tasted, logged in the cellar."},
	{Name: "Art Calendar", Href: "https://easel.stevedylan.dev/feed.xml", Description: "A painting a day from the Art Institute of Chicago."},
}

type CVRole struct {
	Title  string
	Period string
}

type CVJob struct {
	Company string
	Roles   []CVRole
}

var CVJobs = []CVJob{
	{Company: "Stablecore", Roles: []CVRole{{Title: "Senior Solutions Engineer", Period: "Jan 2026 – Present"}}},
	{Company: "Orbiter", Roles: []CVRole{{Title: "Co-Founder", Period: "Jan 2025 – Jan 2026"}}},
	{Company: "OpenZeppelin", Roles: []CVRole{{Title: "Developer Relations", Period: "Jun 2025 – Dec 2025"}}},
	{Company: "Pinata", Roles: []CVRole{
		{Title: "Head of Developer Relations", Period: "Aug 2023 – Jun 2025"},
		{Title: "Head of Community", Period: "Aug 2022 – Aug 2023"},
		{Title: "Community Manager", Period: "Jan 2022 – Aug 2022"},
	}},
	{Company: "Old Point National Bank", Roles: []CVRole{{Title: "Customer Inquiry Specialist", Period: "Dec 2017 – Jan 2022"}}},
	{Company: "Bass Pro Shops", Roles: []CVRole{{Title: "Hunting & Archery Dept. Team Lead", Period: "Jul 2014 – Dec 2017"}}},
}

type Sound struct {
	Name string
	File string
}

var Sounds = []Sound{
	{Name: "Ack", File: "/audio/ack.mp3"},
	{Name: "Airhorn", File: "/audio/airhorn.mp3"},
	{Name: "Anime Wow", File: "/audio/anime-wow.mp3"},
	{Name: "Boom", File: "/audio/boom.mp3"},
	{Name: "Bruh", File: "/audio/bruh.mp3"},
	{Name: "Lizard", File: "/audio/lizard.mp3"},
}

// VideoIDs are the YouTube embeds for /videos.
var VideoIDs = []string{
	"YWlXcZlqrfA",
	"TSo6pDU85dw",
	"lhJwEckGi4U",
	"kMALubK72Q8",
	"GlpfIherX7U",
	"KpwCP1Xil-Q",
}
