package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
)

type SearchResult struct {
	Name string `json:"name"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

type Character struct {
	Name    string   `json:"name"`
	URL     string   `json:"url"`
	Episode []string `json:"episode"`
}

type Pair struct {
	Character1 CharacterShort `json:"character1"`
	Character2 CharacterShort `json:"character2"`
	Episodes   int            `json:"episodes"`
}

type CharacterShort struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	term := r.URL.Query().Get("term")
	limitStr := r.URL.Query().Get("limit")

	limit := -1
	if limitStr != "" {
		l, _ := strconv.Atoi(limitStr)
		limit = l
	}

	results := []SearchResult{}

	endpoints := map[string]string{
		"character": "https://rickandmortyapi.com/api/character/?name=",
		"location":  "https://rickandmortyapi.com/api/location/?name=",
		"episode":   "https://rickandmortyapi.com/api/episode/?name=",
	}

	for t, url := range endpoints {
		resp, err := http.Get(url + term)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		var data struct {
			Results []struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"results"`
		}

		json.NewDecoder(resp.Body).Decode(&data)

		for _, item := range data.Results {
			results = append(results, SearchResult{
				Name: item.Name,
				Type: t,
				URL:  item.URL,
			})
		}
	}

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	json.NewEncoder(w).Encode(results)
}

func fetchAllCharacters() []Character {
	all := []Character{}
	page := 1

	for {
		url := "https://rickandmortyapi.com/api/character?page=" + strconv.Itoa(page)

		resp, err := http.Get(url)
		if err != nil {
			break
		}

		var data struct {
			Info struct {
				Next string `json:"next"`
			} `json:"info"`
			Results []Character `json:"results"`
		}

		json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()

		all = append(all, data.Results...)

		if data.Info.Next == "" {
			break
		}

		page++
	}

	return all
}

func countCommonEpisodes(a, b []string) int {
	set := make(map[string]bool)

	for _, ep := range a {
		set[ep] = true
	}

	count := 0
	for _, ep := range b {
		if set[ep] {
			count++
		}
	}

	return count
}

func topPairsHandler(w http.ResponseWriter, r *http.Request) {
	min, _ := strconv.Atoi(r.URL.Query().Get("min"))
	max, _ := strconv.Atoi(r.URL.Query().Get("max"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if limit == 0 {
		limit = 20
	}

	characters := fetchAllCharacters()

	pairs := []Pair{}

	for i := 0; i < len(characters); i++ {
		for j := i + 1; j < len(characters); j++ {
			common := countCommonEpisodes(characters[i].Episode, characters[j].Episode)

			if (min == 0 || common >= min) && (max == 0 || common <= max) {
				pairs = append(pairs, Pair{
					Character1: CharacterShort{
						Name: characters[i].Name,
						URL:  characters[i].URL,
					},
					Character2: CharacterShort{
						Name: characters[j].Name,
						URL:  characters[j].URL,
					},
					Episodes: common,
				})
			}
		}
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Episodes > pairs[j].Episodes
	})

	if len(pairs) > limit {
		pairs = pairs[:limit]
	}

	json.NewEncoder(w).Encode(pairs)
}

func main() {
	http.HandleFunc("/search", searchHandler)
	http.HandleFunc("/top-pairs", topPairsHandler)

	println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}