package model

import (
	"sort"
	"strings"
)

func NormalizeDependencies(dependencies []string) []string {
	return normalizeTicketIDs(dependencies)
}

func NormalizeChildren(children []string) []string {
	return normalizeTicketIDs(children)
}

func normalizeTicketIDs(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	normalized := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}

		seen[value] = struct{}{}
		normalized = append(normalized, value)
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

func TicketsInParentCycles(parents map[string]string) []string {
	cyclic := make(map[string]struct{})
	ticketIDs := make([]string, 0, len(parents))
	for ticketID := range parents {
		ticketIDs = append(ticketIDs, ticketID)
	}
	sort.Strings(ticketIDs)

	for _, start := range ticketIDs {
		pathIndex := map[string]int{start: 0}
		path := []string{start}
		current := start

		for {
			parentID := strings.TrimSpace(parents[current])
			if parentID == "" {
				break
			}

			if idx, exists := pathIndex[parentID]; exists {
				for _, ticketID := range path[idx:] {
					cyclic[ticketID] = struct{}{}
				}
				break
			}

			pathIndex[parentID] = len(path)
			path = append(path, parentID)
			current = parentID
		}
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
