package response

import (
	"maps"
	"slices"
	"testing"
)

func TestLocaleFilesHaveIdenticalKeys(t *testing.T) {
	th := slices.Sorted(maps.Keys(messages["th"]))
	en := slices.Sorted(maps.Keys(messages["en"]))

	if len(th) == 0 {
		t.Fatal("th locale is empty")
	}
	if !slices.Equal(th, en) {
		t.Errorf("key sets differ\nth: %v\nen: %v", th, en)
	}
}

func TestEveryErrorCodeHasAMessage(t *testing.T) {
	for code := range statuses {
		if messages["en"][string(code)] == "" {
			t.Errorf("no message for %s", code)
		}
	}
}
