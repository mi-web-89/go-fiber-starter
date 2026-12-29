package utils

import "strings"

func GetValidationErrMessages(message string) []string {
	messages := make([]string, 0)

	for _, part := range strings.Split(message, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			messages = append(messages, trimmed)
		}
	}

	return messages
}
