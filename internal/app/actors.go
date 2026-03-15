package app

import (
	"fmt"
	"os"
	"strings"
)

func resolveActorID(explicit string) (string, error) {
	if actorID := strings.TrimSpace(explicit); actorID != "" {
		return actorID, nil
	}

	if actorID := strings.TrimSpace(os.Getenv("WORKBOARD_ACTOR_ID")); actorID != "" {
		return actorID, nil
	}

	threadSuffix := firstHexCharacters(os.Getenv("CODEX_THREAD_ID"), 8)
	if len(threadSuffix) == 8 {
		return "codex-" + threadSuffix, nil
	}

	return "", fmt.Errorf("actor id is required; pass --actor <actor-id> or set WORKBOARD_ACTOR_ID")
}

func firstHexCharacters(value string, limit int) string {
	if limit <= 0 {
		return ""
	}

	var builder strings.Builder
	builder.Grow(limit)
	for _, char := range strings.ToLower(value) {
		if (char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') {
			builder.WriteRune(char)
			if builder.Len() == limit {
				break
			}
		}
	}

	return builder.String()
}
