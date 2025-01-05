// internal/core/github/client.go
package github

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "strings"
    "time"

    "github.com/cdaprod/sanity-backend-dev/internal/models"
)

type Client struct {
    httpClient  *http.Client
    token       string
    username    string
    baseURL     string
    graphqlURL  string
}

func NewClient(token, username string) *Client {
    return &Client{
        httpClient: &http.Client{
            Timeout: time.Second * 30,
        },
        token:      token,
        username:   username,
        baseURL:    "https://api.github.com",
        graphqlURL: "https://api.github.com/graphql",
    }
}

func (c *Client) FetchRepositories(ctx context.Context) ([]*models.Repository, error) {
    query := `
    query($username: String!, $first: Int!, $after: String) {
        user(login: $username) {
            repositories(first: $first, after: $after, orderBy: {field: UPDATED_AT, direction: DESC}) {
                nodes {
                    id
                    name
                    description
                    url
                    stargazerCount
                    forks {
                        totalCount
                    }
                    primaryLanguage {
                        name
                    }
                    languages(first: 10) {
                        nodes {
                            name
                        }
                    }
                    createdAt
                    updatedAt
                    pushedAt
                    object(expression: "HEAD") {
                        ... on Commit {
                            tree {
                                entries {
                                    name
                                    type
                                }
                            }
                        }
                    }
                }
                pageInfo {
                    hasNextPage
                    endCursor
                }
            }
        }
    }`

    variables := map[string]interface{}{
        "username": c.username,
        "first":    100,
        "after":    nil,
    }

    var allRepos []*models.Repository
    hasNextPage := true
    
    for hasNextPage {
        resp, err := c.graphqlRequest(ctx, query, variables)
        if err != nil {
            return nil, fmt.Errorf("graphql request failed: %w", err)
        }

        repos, nextCursor, hasNext, err := c.parseRepositoryResponse(resp)
        if err != nil {
            return nil, fmt.Errorf("failed to parse response: %w", err)
        }

        allRepos = append(allRepos, repos...)
        hasNextPage = hasNext
        variables["after"] = nextCursor
    }

    return allRepos, nil
}

func (c *Client) graphqlRequest(ctx context.Context, query string, variables map[string]interface{}) (map[string]interface{}, error) {
    reqBody, err := json.Marshal(map[string]interface{}{
        "query":     query,
        "variables": variables,
    })
    if err != nil {
        return nil, err
    }

    req, err := http.NewRequestWithContext(ctx, "POST", c.graphqlURL, strings.NewReader(string(reqBody)))
    if err != nil {
        return nil, err
    }

    req.Header.Set("Authorization", "Bearer "+c.token)
    req.Header.Set("Content-Type", "application/json")

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("graphql request failed with status: %d", resp.StatusCode)
    }

    var result map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    if errors, ok := result["errors"].([]interface{}); ok && len(errors) > 0 {
        return nil, fmt.Errorf("graphql errors: %v", errors)
    }

    return result, nil
}

func (c *Client) parseRepositoryResponse(resp map[string]interface{}) ([]*models.Repository, string, bool, error) {
    data, ok := resp["data"].(map[string]interface{})
    if !ok {
        return nil, "", false, fmt.Errorf("invalid response structure: missing data field")
    }

    user, ok := data["user"].(map[string]interface{})
    if !ok {
        return nil, "", false, fmt.Errorf("invalid response structure: missing user field")
    }

    repositories, ok := user["repositories"].(map[string]interface{})
    if !ok {
        return nil, "", false, fmt.Errorf("invalid response structure: missing repositories field")
    }

    nodes, ok := repositories["nodes"].([]interface{})
    if !ok {
        return nil, "", false, fmt.Errorf("invalid response structure: missing nodes field")
    }

    pageInfo, ok := repositories["pageInfo"].(map[string]interface{})
    if !ok {
        return nil, "", false, fmt.Errorf("invalid response structure: missing pageInfo")
    }

    hasNextPage, _ := pageInfo["hasNextPage"].(bool)
    endCursor, _ := pageInfo["endCursor"].(string)

    var repos []*models.Repository

    for _, node := range nodes {
        repo, err := c.parseRepositoryNode(node.(map[string]interface{}))
        if err != nil {
            return nil, "", false, fmt.Errorf("failed to parse repository node: %w", err)
        }
        repos = append(repos, repo)
    }

    return repos, endCursor, hasNextPage, nil
}

func (c *Client) parseRepositoryNode(node map[string]interface{}) (*models.Repository, error) {
    // Parse basic fields
    id, _ := node["id"].(string)
    name, _ := node["name"].(string)
    description, _ := node["description"].(string)
    url, _ := node["url"].(string)
    stargazerCount := int(node["stargazerCount"].(float64))

    // Parse forks count
    forks, ok := node["forks"].(map[string]interface{})
    forksCount := 0
    if ok {
        forksCount = int(forks["totalCount"].(float64))
    }

    // Parse primary language
    var primaryLang string
    if langData, ok := node["primaryLanguage"].(map[string]interface{}); ok && langData != nil {
        primaryLang, _ = langData["name"].(string)
    }

    // Parse languages
    var languages []string
    if langsData, ok := node["languages"].(map[string]interface{}); ok {
        if langNodes, ok := langsData["nodes"].([]interface{}); ok {
            for _, langNode := range langNodes {
                if lang, ok := langNode.(map[string]interface{}); ok {
                    if langName, ok := lang["name"].(string); ok {
                        languages = append(languages, langName)
                    }
                }
            }
        }
    }

    // Parse dates
    createdAt, err := time.Parse(time.RFC3339, node["createdAt"].(string))
    if err != nil {
        return nil, fmt.Errorf("invalid createdAt date: %w", err)
    }

    updatedAt, err := time.Parse(time.RFC3339, node["updatedAt"].(string))
    if err != nil {
        return nil, fmt.Errorf("invalid updatedAt date: %w", err)
    }

    pushedAt, err := time.Parse(time.RFC3339, node["pushedAt"].(string))
    if err != nil {
        return nil, fmt.Errorf("invalid pushedAt date: %w", err)
    }

    // Check for Dockerfile and GitHub Actions workflows
    hasDockerfile := false
    hasWorkflows := false
    if obj, ok := node["object"].(map[string]interface{}); ok && obj != nil {
        if tree, ok := obj["tree"].(map[string]interface{}); ok && tree != nil {
            if entries, ok := tree["entries"].([]interface{}); ok {
                for _, entry := range entries {
                    if e, ok := entry.(map[string]interface{}); ok {
                        name, _ := e["name"].(string)
                        if strings.EqualFold(name, "Dockerfile") {
                            hasDockerfile = true
                        }
                        if strings.HasPrefix(name, ".github/workflows/") {
                            hasWorkflows = true
                        }
                    }
                }
            }
        }
    }

    return &models.Repository{
        ID:             id,
        Name:           name,
        Description:    description,
        URL:            url,
        StargazerCount: stargazerCount,
        ForksCount:     forksCount,
        Language:       primaryLang,
        CreatedAt:      createdAt,
        UpdatedAt:      updatedAt,
        PushedAt:       pushedAt,
        Languages:      languages,
        HasDockerfile:  hasDockerfile,
        HasWorkflows:   hasWorkflows,
    }, nil
}

// Additional helper methods for the GitHub client

func (c *Client) GetRepositoryTopics(ctx context.Context, owner, repo string) ([]string, error) {
    query := `
    query($owner: String!, $name: String!) {
        repository(owner: $owner, name: $name) {
            repositoryTopics(first: 100) {
                nodes {
                    topic {
                        name
                    }
                }
            }
        }
    }`

    variables := map[string]interface{}{
        "owner": owner,
        "name":  repo,
    }

    resp, err := c.graphqlRequest(ctx, query, variables)
    if err != nil {
        return nil, err
    }

    var topics []string
    if data, ok := resp["data"].(map[string]interface{}); ok {
        if repo, ok := data["repository"].(map[string]interface{}); ok {
            if repoTopics, ok := repo["repositoryTopics"].(map[string]interface{}); ok {
                if nodes, ok := repoTopics["nodes"].([]interface{}); ok {
                    for _, node := range nodes {
                        if topicNode, ok := node.(map[string]interface{}); ok {
                            if topic, ok := topicNode["topic"].(map[string]interface{}); ok {
                                if name, ok := topic["name"].(string); ok {
                                    topics = append(topics, name)
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    return topics, nil
}

func (c *Client) GetRepositoryContributors(ctx context.Context, owner, repo string) ([]string, error) {
    query := `
    query($owner: String!, $name: String!) {
        repository(owner: $owner, name: $name) {
            collaborators(first: 100) {
                nodes {
                    login
                }
            }
        }
    }`

    variables := map[string]interface{}{
        "owner": owner,
        "name":  repo,
    }

    resp, err := c.graphqlRequest(ctx, query, variables)
    if err != nil {
        return nil, err
    }

    var contributors []string
    if data, ok := resp["data"].(map[string]interface{}); ok {
        if repo, ok := data["repository"].(map[string]interface{}); ok {
            if collabs, ok := repo["collaborators"].(map[string]interface{}); ok {
                if nodes, ok := collabs["nodes"].([]interface{}); ok {
                    for _, node := range nodes {
                        if collab, ok := node.(map[string]interface{}); ok {
                            if login, ok := collab["login"].(string); ok {
                                contributors = append(contributors, login)
                            }
                        }
                    }
                }
            }
        }
    }

    return contributors, nil
}