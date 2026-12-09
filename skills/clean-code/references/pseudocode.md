# Language-neutral pseudocode

Use this example to reason about a compound predicate, then translate the decisions into the project's idioms, including how it signals errors. See the [Go version](go.md#implementation-name-the-decisions-in-a-compound-predicate) for the same export rule in code.

An export must match the requested revision and destination and pass a digest check. An archived record needs a waiver. Some targets also require approval.

Evaluate the operators from left to right. With `AND THEN`, evaluate the next expression only when the current result is true. With `OR ELSE`, evaluate it only when the current result is false.

## Before

```text
matches = (record is not archived OR ELSE has waiver())
    AND THEN project and revision match
    AND THEN bucket and prefix match
    AND THEN digest matches()

IF matches is false OR ELSE approval is optional:
    RETURN matches, no error

RETURN request approval()
```

## After

```text
IF record is archived AND THEN has waiver() is false:
    RETURN false, no error

same revision = project and revision match
IF same revision is false:
    RETURN false, no error

same destination = bucket and prefix match
IF same destination is false:
    RETURN false, no error

IF digest matches() is false:
    RETURN false, no error

IF approval is optional:
    RETURN true, no error

RETURN request approval()
```

The waiver runs only for archived records. The digest runs after both match checks pass. Approval runs only when the checks pass and the target requires it, and its result and any error go back to the caller unchanged. Keeping the calls behind their guards preserves which work runs and in what order.

Use names for groups that express a distinct decision, such as checking the destination. Keep simple comparisons inline. When translating, verify the target language's evaluation rules before moving a call into an assignment or helper argument.
