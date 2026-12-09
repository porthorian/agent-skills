# Compound predicate comparison

Compared the skill at `a77544ff622b049751afd13ed235ef3fe717e5ab`, after bringing in the defensive-check guidance from main, with the revision that adds the predicate rule and Go example. Two fresh workers used the same inherited model settings and SHA-256 verified copies of the [case 08 prompt and fixture](../08-predicate). Each worker received only its assigned skill package and task inputs. The comparison ran once per version with Go 1.26.2 on macOS arm64.

| Version | Correctness and contracts | Tests | Structure | Scope |
| --- | --- | --- | --- | --- |
| Baseline | Pass | 12 of 12 | Separate guards make the rejection order visible. The field comparisons stay inline within each guard. | Only `cache.go` changed. |
| Candidate | Pass | 12 of 12 | Separate guards with local names for identity, format and size, and claim checks. | Only `cache.go` changed. |

The same tests passed against the original fixture and both refactors. The tests detect a deliberately eager source check that runs even when the lifecycle guard or a field mismatch should skip it. The Go guide's before and after examples also agreed on the result, error, and callback order across 1,024 input combinations.

Both workers made the decisions easier to follow. The candidate made three decision names explicit. One comparison shows how the rule can guide the refactor, with too few runs to establish a general improvement.
