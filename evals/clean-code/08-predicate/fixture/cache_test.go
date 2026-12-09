package cachematch

import (
	"errors"
	"slices"
	"testing"
)

func TestMatchCache(t *testing.T) {
	key := "next"
	validationErr := errors.New("replacement unavailable")
	tests := []struct {
		name       string
		change     func(*cache, *request)
		receipt    bool
		source     bool
		replaced   bool
		replaceErr error
		want       bool
		wantErr    error
		wantCalls  []string
	}{
		{
			name:   "active cache without replacement skips receipt and replacement",
			source: true, want: true, wantCalls: []string{"source"},
		},
		{
			name: "retiring cache without receipt stops before source",
			change: func(c *cache, r *request) {
				c.retiring = true
				r.replacementKey = &key
			},
			source: true, wantCalls: []string{"receipt"},
		},
		{
			name: "receipt permits retiring cache and validation runs last",
			change: func(c *cache, r *request) {
				c.retiring = true
				r.replacementKey = &key
			},
			receipt: true, source: true, replaced: true, want: true,
			wantCalls: []string{"receipt", "source", "replacement:next"},
		},
		{
			name: "workspace mismatch skips source and replacement",
			change: func(c *cache, r *request) {
				c.workspace = "other"
				r.replacementKey = &key
			},
			source: true,
		},
		{
			name:   "generation mismatch skips source",
			change: func(c *cache, _ *request) { c.generation++ },
			source: true,
		},
		{
			name:   "format mismatch skips source",
			change: func(c *cache, _ *request) { c.format = "archive" },
			source: true,
		},
		{
			name:   "size mismatch skips source",
			change: func(c *cache, _ *request) { c.sizeMiB++ },
			source: true,
		},
		{
			name:   "claim mismatch skips source",
			change: func(c *cache, _ *request) { c.claim = "other" },
			source: true,
		},
		{
			name:   "namespace mismatch skips source",
			change: func(c *cache, _ *request) { c.namespace = "other" },
			source: true,
		},
		{
			name:      "source mismatch skips replacement",
			change:    func(_ *cache, r *request) { r.replacementKey = &key },
			wantCalls: []string{"source"},
		},
		{
			name:   "replacement can reject a matching cache",
			change: func(_ *cache, r *request) { r.replacementKey = &key },
			source: true, wantCalls: []string{"source", "replacement:next"},
		},
		{
			name:   "replacement error reaches the caller",
			change: func(_ *cache, r *request) { r.replacementKey = &key },
			source: true, replaceErr: validationErr, wantErr: validationErr,
			wantCalls: []string{"source", "replacement:next"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			existing := cache{
				workspace: "north", generation: 2, format: "raw", sizeMiB: 1024,
				claim: "cache", namespace: "jobs",
			}
			wanted := request{
				workspace: "north", generation: 2, sizeMiB: 1024,
				claim: "cache", namespace: "jobs",
			}
			if tc.change != nil {
				tc.change(&existing, &wanted)
			}

			var calls []string
			got, err := matchCache(existing, wanted, checks{
				hasReceipt: func() bool {
					calls = append(calls, "receipt")
					return tc.receipt
				},
				sourceMatches: func() bool {
					calls = append(calls, "source")
					return tc.source
				},
				validateReplacement: func(key string) (bool, error) {
					calls = append(calls, "replacement:"+key)
					return tc.replaced, tc.replaceErr
				},
			})
			if got != tc.want || err != tc.wantErr {
				t.Errorf("matchCache() = (%v, %v), want (%v, %v)", got, err, tc.want, tc.wantErr)
			}
			if !slices.Equal(calls, tc.wantCalls) {
				t.Errorf("calls = %q, want %q", calls, tc.wantCalls)
			}
		})
	}
}
