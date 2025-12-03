package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <github-username>")
		os.Exit(0)
	}

	username := os.Args[1]
	activities, err := FetchGithubActivities(username)
	if err != nil {
		fmt.Printf("Error fetching activities: %v\n", err)
		return
	}

	DisplayRecentActivities(activities)
	os.Exit(0)
}

func FetchGithubActivities(username string) ([]map[string]interface{}, error) {
	httpClient := &http.Client{}

	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	response, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, err
	}

	var result []map[string]interface{}

	err = json.NewDecoder(response.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func DisplayRecentActivities(activities []map[string]interface{}) {
	for i, activity := range activities {
		if i >= 10 {
			return
		}

		eventType := activity["type"].(string)

		repo := activity["repo"].(map[string]interface{})
		repoName := repo["name"].(string)

		payload := activity["payload"].(map[string]interface{})

		switch eventType {

		case "PushEvent":
			ref := ""
			if payload["ref"] != nil {
				refRaw := payload["ref"].(string)
				if len(refRaw) > 0 {
					parts := strings.Split(refRaw, "/")
					ref = parts[len(parts)-1]
				}
			}

			fmt.Printf("- Pushed code to %s (branch: %s)\n", repoName, ref)

		case "IssuesEvent":
			action := payload["action"]
			fmt.Printf("- Issue %v in %s\n", action, repoName)

		case "WatchEvent":
			fmt.Printf("- Starred %s\n", repoName)

		case "ForkEvent":
			fmt.Printf("- Forked %s\n", repoName)

		case "CreateEvent":
			fmt.Printf("- Created %s in %s\n", payload["ref_type"], repoName)

		default:
			fmt.Printf("- %s in %s\n", eventType, repoName)
		}
	}
}
