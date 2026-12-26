package main

import (
	"strings"
	"testing"

	pbv1 "github.com/torana-edge/torana-plugin-sdk/pb/v1"
	"github.com/torana-edge/torana-plugin-sdk/sdktest"
)

func autoClassifier(inputs string) string {
	return strings.Replace(shadowConfigJSON, `"mode":"shadow"`,
		`"mode":"auto","classifier":{"enabled":true,"decision_model":"test","question":"Choose a tier","inputs":"`+inputs+`","max_state_bytes":256}`, 1)
}

func TestClassifierChecksEvidenceBeforeRouting(t *testing.T) {
	const strong = `"type":"choice","choice":"strong","confidence":0.99`
	for _, tc := range []struct {
		name, answer, usage string
		wantRoute           bool
		wantOutcome         string
	}{
		{"no extensions", strong, "", true, ""},
		{"passed", strong + `,"abstention":"passed","low_confidence":false,"action":{"act_probability":1}`, `"truncated":false,"state_tokens_dropped":0,"truncated_questions":[]`, true, ""},
		{"truncated", strong, `"truncated":true`, false, "classifier_truncated"},
		{"dropped state", strong, `"state_tokens_dropped":12`, false, "classifier_truncated"},
		{"question cut", strong, `"truncated_questions":["route"]`, false, "classifier_truncated"},
		{"abstained", strong + `,"abstention":"abstained"`, "", false, "classifier_abstained"},
		{"unevaluated", strong + `,"abstention":"unevaluated"`, "", false, "classifier_abstained"},
		{"low confidence", strong + `,"low_confidence":true`, "", false, "classifier_abstained"},
		{"malformed flag", strong, `"truncated":"false"`, false, "malformed_response"},
		{"duplicate flag", strong, `"truncated":true,"truncated":false`, false, "malformed_response"},
		{"keep confidence threshold", `"type":"choice","choice":"strong","confidence":0.79,"answer_confidence":0.99`, "", false, "shadow_hold"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := sdktest.New(t).SetConfig(autoClassifier("user_turn+signals"))
			body := `{"answers":{"route":{` + tc.answer + `}}`
			if tc.usage != "" {
				body += `,"usage":{` + tc.usage + `}`
			}
			stubDecision(h, 200, []byte(body+"}"), nil)
			if res := h.BeforeRequest(request("session", "Fix this race")); res.Err != nil {
				t.Fatal(res.Err)
			}
			got := routes(h)
			if (tc.wantRoute && (len(got) != 1 || got[0].Model != "strong-model")) || (!tc.wantRoute && len(got) != 0) {
				t.Fatalf("routes = %v, want route = %v", got, tc.wantRoute)
			}
			if tc.wantOutcome != "" {
				for _, metric := range h.Metrics() {
					if metric.Name == metricDecisionName && metric.Labels["outcome"] == tc.wantOutcome {
						return
					}
				}
				t.Fatalf("missing %q in metrics: %v", tc.wantOutcome, h.Metrics())
			}
		})
	}
}

func TestClassifierSkipsOverlongTurnsInsteadOfSendingAPrefix(t *testing.T) {
	for _, tc := range []struct {
		inputs, text string
		calls        int
	}{
		{"user_turn+signals", strings.Repeat("a", 256), 1},
		{"user_turn+signals", strings.Repeat("a", 255) + "é", 0},
		{"signals", strings.Repeat("a", 257), 1},
	} {
		h := sdktest.New(t).SetConfig(autoClassifier(tc.inputs))
		calls := 0
		stubDecision(h, 200, response("strong", 0.99), func(*pbv1.OutboundHTTPRequestArgs) { calls++ })
		if res := h.BeforeRequest(request("session", tc.text)); res.Err != nil {
			t.Fatal(res.Err)
		}
		if calls != tc.calls || len(routes(h)) != tc.calls {
			t.Fatalf("%s, %d bytes: calls=%d, routes=%v, want %d each", tc.inputs, len(tc.text), calls, routes(h), tc.calls)
		}
	}
}

func TestClassifierAbstentionPreservesLocalEscalation(t *testing.T) {
	h := sdktest.New(t).SetConfig(autoClassifier("signals"))
	body := []byte(`{"answers":{"route":{"type":"choice","choice":"hold","confidence":0.99,"abstention":"abstained"}}}`)
	calls := 0
	stubDecision(h, 200, body, func(*pbv1.OutboundHTTPRequestArgs) { calls++ })
	req := request("local", "Try another way")
	history := req.Messages
	failed := true
	history[3].Blocks[0].GetToolResult().IsError = &failed
	// First request, failed tool continuation, then a new user turn.
	for _, count := range []int{2, 4, 5} {
		req.Messages = history[:count]
		if res := h.BeforeRequest(req); res.Err != nil {
			t.Fatal(res.Err)
		}
		if count < 5 && len(routes(h)) != 0 {
			t.Fatal("routed before the new user turn")
		}
	}
	if got := routes(h); calls != 2 || len(got) != 1 || got[0].Model != "strong-model" {
		t.Fatalf("classifier calls = %d, routes = %v", calls, got)
	}
}
