package validator

import (
	"errors"
	"testing"
)

func TestDisconnectedValidations(t *testing.T) {
	node := func(connected map[string]bool) NodeUptimes {
		return NodeUptimes{Endpoint: "node", Connected: connected}
	}
	results := []NodeUptimes{
		node(map[string]bool{"up": true, "down": false, "lone": false, "split": true}),
		node(map[string]bool{"up": true, "down": false, "lone": false, "split": true}),
		node(map[string]bool{"up": true, "down": false, "lone": false, "split": false}),
		// One node still sees "lone": not enough to count as connected.
		node(map[string]bool{"up": false, "down": false, "lone": true, "split": false}),
		// Failed nodes are ignored, whatever they hold.
		{Endpoint: "failed", Err: errors.New("timeout"), Connected: map[string]bool{"up": false}},
	}

	got := DisconnectedValidations(results)
	want := map[string]bool{"down": true, "lone": true}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for id := range want {
		if !got[id] {
			t.Fatalf("expected %s to be disconnected, got %v", id, got)
		}
	}
}
