package main

func fetchTasks(baseURL, availability string) []Issue {
	var availabilityValue string

	switch availability {
	case "Low":
		availabilityValue = "1"
	case "Medium":
		availabilityValue = "3"
	case "High":
		availabilityValue = "5"
	default:
		availabilityValue = "1"
	}

	fullURL := baseURL + "?sort=estimate&" + "limit=" + availabilityValue

	return getIssues(fullURL)
}
