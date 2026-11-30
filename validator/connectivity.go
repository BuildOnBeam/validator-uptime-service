package validator

// DisconnectedValidations returns the validation IDs that a majority of the
// responding nodes report as not connected. A single node seeing a validator
// is not enough: nodes on different versions can disagree, so the majority
// view is used.
func DisconnectedValidations(results []NodeUptimes) map[string]bool {
	reported := make(map[string]int)
	connected := make(map[string]int)
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		for id, ok := range r.Connected {
			reported[id]++
			if ok {
				connected[id]++
			}
		}
	}

	disconnected := make(map[string]bool)
	for id, n := range reported {
		if connected[id]*2 < n {
			disconnected[id] = true
		}
	}
	return disconnected
}
