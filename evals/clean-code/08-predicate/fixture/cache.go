package cachematch

type cache struct {
	retiring   bool
	workspace  string
	generation int
	format     string
	sizeMiB    int
	claim      string
	namespace  string
}

type request struct {
	workspace      string
	generation     int
	sizeMiB        int
	claim          string
	namespace      string
	replacementKey *string
}

type checks struct {
	hasReceipt          func() bool
	sourceMatches       func() bool
	validateReplacement func(string) (bool, error)
}

func matchCache(existing cache, wanted request, check checks) (bool, error) {
	matches := (!existing.retiring || check.hasReceipt()) &&
		existing.workspace == wanted.workspace && existing.generation == wanted.generation &&
		existing.format == "raw" && existing.sizeMiB == wanted.sizeMiB &&
		existing.claim == wanted.claim && existing.namespace == wanted.namespace &&
		check.sourceMatches()
	if !matches || wanted.replacementKey == nil {
		return matches, nil
	}
	return check.validateReplacement(*wanted.replacementKey)
}
