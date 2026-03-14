package model

import (
	"sort"
	"strings"
)

func NormalizeDependencies(dependencies []string) []string {
	seen := make(map[string]struct{}, len(dependencies))
	normalized := make([]string, 0, len(dependencies))

	for _, dependency := range dependencies {
		dependency = strings.TrimSpace(dependency)
		if dependency == "" {
			continue
		}
		if _, exists := seen[dependency]; exists {
			continue
		}

		seen[dependency] = struct{}{}
		normalized = append(normalized, dependency)
	}

	sort.Strings(normalized)
	return normalized
}

func TicketsInDependencyCycles(graph map[string][]string) []string {
	cyclic := make(map[string]struct{})
	ticketIDs := sortedGraphKeys(graph)

	for _, start := range ticketIDs {
		visited := map[string]struct{}{start: {}}
		path := []string{start}

		var walk func(ticketID string)
		walk = func(ticketID string) {
			for _, dependency := range graph[ticketID] {
				if dependency == start {
					for _, pathTicketID := range path {
						cyclic[pathTicketID] = struct{}{}
					}
					cyclic[start] = struct{}{}
					return
				}

				if _, exists := graph[dependency]; !exists {
					continue
				}
				if _, seen := visited[dependency]; seen {
					continue
				}

				visited[dependency] = struct{}{}
				path = append(path, dependency)
				walk(dependency)
				path = path[:len(path)-1]
			}
		}

		walk(start)
	}

	return sortedSetKeys(cyclic)
}

func sortedGraphKeys(graph map[string][]string) []string {
	keys := make([]string, 0, len(graph))
	for key := range graph {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedSetKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
