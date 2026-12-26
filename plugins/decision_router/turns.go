package main

import (
	"encoding/json"
	"strings"

	pbv1 "github.com/torana-edge/torana-plugin-sdk/pb/v1"
)

func conversationID(req *pbv1.ChatRequest) string {
	if req == nil || len(req.ToranaMetaJson) == 0 {
		return ""
	}
	var meta struct {
		ConversationID string `json:"_conversation_id"`
	}
	if json.Unmarshal(req.ToranaMetaJson, &meta) != nil {
		return ""
	}
	return meta.ConversationID
}

func latestUserText(req *pbv1.ChatRequest) string {
	if req == nil {
		return ""
	}
	for i := len(req.Messages) - 1; i >= 0; i-- {
		message := req.Messages[i]
		if message == nil || message.Role != "user" {
			continue
		}
		var parts []string
		for _, block := range message.Blocks {
			if block != nil && block.GetText() != nil {
				parts = append(parts, block.GetText().Text)
			}
		}
		if joined := strings.Join(parts, "\n"); strings.TrimSpace(joined) != "" {
			return joined
		}
	}
	return ""
}
