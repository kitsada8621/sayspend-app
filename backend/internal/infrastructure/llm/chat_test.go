package llm

import (
	"strings"
	"testing"
)

// Some providers leave the index of a tool call part out.
func TestToolCallPartsWithoutAnIndexStayApart(t *testing.T) {
	part := func(call string) string { return `data: {"choices":[{"delta":{"tool_calls":[` + call + `]}}]}` + "\n" }
	body := part(`{"id":"a","function":{"name":"one","arguments":"{\"x\""}}`) +
		part(`{"function":{"arguments":":1}"}}`) +
		part(`{"id":"b","function":{"name":"two","arguments":"{}"}}`) +
		"data: [DONE]\n"

	calls, err := readStream(strings.NewReader(body), func(string) error { return nil })

	if err != nil || len(calls) != 2 || calls[0].Name != "one" || calls[0].Arguments != `{"x":1}` ||
		calls[1].ID != "b" || calls[1].Name != "two" {
		t.Errorf("calls = %+v, %v", calls, err)
	}
}
