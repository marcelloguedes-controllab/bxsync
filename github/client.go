package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"
)

type Client struct {
	GitHub *github.Client
	Token  string
	Owner  string
	Repo   string
}

func NewClient(token, owner, repo string) *Client {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)

	client := github.NewClient(tc)
	return &Client{
		GitHub: client,
		Token:  token,
		Owner:  owner,
		Repo:   repo,
	}
}

func (c *Client) CreateIssue(title, body string, labels []string) (*github.Issue, error) {
	ctx := context.Background()
	issueReq := &github.IssueRequest{
		Title:  &title,
		Body:   &body,
		Labels: &labels,
	}

	issue, _, err := c.GitHub.Issues.Create(ctx, c.Owner, c.Repo, issueReq)
	if err != nil {
		return nil, fmt.Errorf("github API failed: %v", err)
	}

	return issue, nil
}

// AddToProjectV2 adds an issue to a ProjectsV2 project given its title.
func (c *Client) AddToProjectV2(issueNodeID string, projectTitle string) error {
	projectNodeID, err := c.GetProjectV2ID(projectTitle)
	if err != nil {
		return err
	}

	mutation := fmt.Sprintf(`
		mutation {
			addProjectV2ItemById(input: {projectId: "%s", contentId: "%s"}) {
				item {
					id
				}
			}
		}
	`, projectNodeID, issueNodeID)

	return c.DoGraphQL(mutation, nil)
}

func (c *Client) GetProjectV2ID(title string) (string, error) {
	query := fmt.Sprintf(`
	query {
		organization(login: "%s") {
			projectsV2(first: 20, query: "title:%s") {
				nodes {
					id
					title
				}
			}
		}
	}`, c.Owner, title)

	var result struct {
		Data struct {
			Organization struct {
				ProjectsV2 struct {
					Nodes []struct {
						ID    string `json:"id"`
						Title string `json:"title"`
					} `json:"nodes"`
				} `json:"projectsV2"`
			} `json:"organization"`
		} `json:"data"`
	}

	err := c.DoGraphQL(query, &result)
	if err != nil {
		return "", err
	}

	for _, node := range result.Data.Organization.ProjectsV2.Nodes {
		if node.Title == title {
			return node.ID, nil
		}
	}

	return "", fmt.Errorf("project with title '%s' not found", title)
}

func (c *Client) GetProjectV2ItemFields(issueNodeID string) (map[string]string, error) {
	query := fmt.Sprintf(`
	query {
		node(id: "%s") {
			... on Issue {
				projectItems(first: 5) {
					nodes {
						fieldValues(first: 20) {
							nodes {
								... on ProjectV2ItemFieldTextValue {
									text
									field { ... on ProjectV2FieldCommon { name } }
								}
								... on ProjectV2ItemFieldDateValue {
									date
									field { ... on ProjectV2FieldCommon { name } }
								}
								... on ProjectV2ItemFieldSingleSelectValue {
									name
									field { ... on ProjectV2FieldCommon { name } }
								}
							}
						}
					}
				}
			}
		}
	}`, issueNodeID)

	var result struct {
		Data struct {
			Node struct {
				ProjectItems struct {
					Nodes []struct {
						FieldValues struct {
							Nodes []interface{} `json:"nodes"`
						} `json:"fieldValues"`
					} `json:"nodes"`
				} `json:"projectItems"`
			} `json:"node"`
		} `json:"data"`
	}

	err := c.DoGraphQL(query, &result)
	if err != nil {
		return nil, err
	}

	fields := make(map[string]string)
	if len(result.Data.Node.ProjectItems.Nodes) > 0 {
		// Just take the first project item for now
		nodes := result.Data.Node.ProjectItems.Nodes[0].FieldValues.Nodes
		for _, rawNode := range nodes {
			m, ok := rawNode.(map[string]interface{})
			if !ok {
				continue
			}

			val := ""
			if v, exists := m["text"]; exists && v != nil {
				val = v.(string)
			} else if v, exists := m["date"]; exists && v != nil {
				val = v.(string)
			} else if v, exists := m["name"]; exists && v != nil {
				val = v.(string)
			}

			if field, exists := m["field"].(map[string]interface{}); exists {
				if name, exists := field["name"].(string); exists {
					fields[name] = val
				}
			}
		}
	}

	return fields, nil
}

func (c *Client) DoGraphQL(query string, target interface{}) error {
	payload := map[string]string{"query": query}
	jsonPayload, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPost, "https://api.github.com/graphql", strings.NewReader(string(jsonPayload)))
	req.Header.Add("Authorization", "Bearer "+c.Token)
	req.Header.Add("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("graphql failed: %s", string(body))
	}

	if target != nil {
		body, _ := ioutil.ReadAll(resp.Body)
		return json.Unmarshal(body, target)
	}

	return nil
}
