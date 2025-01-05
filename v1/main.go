package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type Repository struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Language    string   `json:"language"`
	Stars       int      `json:"stars"`
	Forks       int      `json:"forks"`
	Topics      []string `json:"topics"`
	UpdatedAt   string   `json:"updated_at"`
}

type EnrichedRepository struct {
	Repository
	HighlightColor string   `json:"highlight_color,omitempty"`
	Group          string   `json:"group,omitempty"`
	Capabilities   []string `json:"capabilities,omitempty"`
	Size           int      `json:"size,omitempty"`
}

func main() {
	http.HandleFunc("/api/repos", handleRepos)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port
	}

	log.Printf("Server running on port %s\n", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))
}

func handleRepos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("Fetching GitHub data...")
	repos, err := fetchGitHubData()
	if err != nil {
		log.Printf("Error fetching GitHub data: %v\n", err)
		http.Error(w, "Failed to fetch GitHub data", http.StatusInternalServerError)
		return
	}

	log.Println("Enriching data...")
	enrichedRepos := enrichData(repos)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(enrichedRepos); err != nil {
		log.Printf("Error encoding response: %v\n", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func fetchGitHubData() ([]Repository, error) {
	// GitHub GraphQL API URL
	apiURL := "https://api.github.com/graphql"

	// Read GitHub Personal Access Token from the environment
	token := os.Getenv("GITHUB_PERSONAL_ACCESS_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("GITHUB_PERSONAL_ACCESS_TOKEN is not set")
	}

	// GraphQL query to fetch repositories
	query := `
		query {
			viewer {
				repositories(first: 50, orderBy: {field: UPDATED_AT, direction: DESC}) {
					edges {
						node {
							id
							name
							url
							description
							primaryLanguage {
								name
							}
							stargazerCount
							forkCount
							topics: repositoryTopics(first: 10) {
								nodes {
									topic {
										name
									}
								}
							}
							updatedAt
						}
					}
				}
			}
		}
	`

	// Prepare the request
	reqBody := fmt.Sprintf(`{"query":%q}`, query)
	req, err := http.NewRequest("POST", apiURL, strings.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// Make the request
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status: %s", resp.Status)
	}

	// Parse the response
	var data struct {
		Data struct {
			Viewer struct {
				Repositories struct {
					Edges []struct {
						Node struct {
							ID          string `json:"id"`
							Name        string `json:"name"`
							URL         string `json:"url"`
							Description string `json:"description"`
							PrimaryLanguage struct {
								Name string `json:"name"`
							} `json:"primaryLanguage"`
							StargazerCount int `json:"stargazerCount"`
							ForkCount      int `json:"forkCount"`
							Topics         struct {
								Nodes []struct {
									Topic struct {
										Name string `json:"name"`
									} `json:"topic"`
								} `json:"nodes"`
							} `json:"topics"`
							UpdatedAt string `json:"updatedAt"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"repositories"`
			} `json:"viewer"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Transform data to Repository format
	var repos []Repository
	for _, edge := range data.Data.Viewer.Repositories.Edges {
		node := edge.Node
		var topics []string
		for _, topic := range node.Topics.Nodes {
			topics = append(topics, topic.Topic.Name)
		}
		repos = append(repos, Repository{
			ID:          node.ID,
			Name:        node.Name,
			URL:         node.URL,
			Description: node.Description,
			Language:    node.PrimaryLanguage.Name,
			Stars:       node.StargazerCount,
			Forks:       node.ForkCount,
			Topics:      topics,
			UpdatedAt:   node.UpdatedAt,
		})
	}

	return repos, nil
}

func enrichData(repos []Repository) []EnrichedRepository {
	// Example enrichment logic
	var enriched []EnrichedRepository
	for _, repo := range repos {
		enriched = append(enriched, EnrichedRepository{
			Repository:    repo,
			HighlightColor: "#FFD700", // Example static enrichment
			Group:          "Example Group",
			Capabilities:   []string{"CI/CD", "Automation"},
			Size:           repo.Stars / 10, // Example derived field
		})
	}
	return enriched
}