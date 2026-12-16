# cli

## 2.2.0

### Minor Changes

- 2670c78: `infrastructure location delete` can now check whether a location can be deleted before deleting it: the new `--dry-run` flag reports whether the deletion can start, in human or structured output, without starting anything. When the location cannot be deleted, the command lists the profiles that are still installed on it. A location that cannot be reached and a temporarily unavailable deletion service are reported as two distinct failures.

  The command now exits with a non-zero status on failure, including a deletion blocked by the preflight, where it used to print the error on stderr and exit successfully. Scripts that gate on the exit code will start seeing those failures.

## 2.0.2

### Patch Changes

- af6d0ca: Clarify the redundancy class prompts in `swarm create --interactive`: the anti-affinity group is described as a per-node cap, the location and disk questions no longer hide N and K behind bare letters, the nodes-needed hint rounds up instead of down, and the recap shows storage overhead and tolerated failures. The wizard now also warns, without blocking, when the anti-affinity cap is larger than the local tolerance, so a single node failure could erase more disks than K.
- f2f3b4b: The `go install` installation mode now produces a binary named `ds3-composer` instead of `composer-cli`. The module path is now `github.com/cubbit/composer-cli/v2` so Go accepts the existing 2.x tags, and the install command is `go install github.com/cubbit/composer-cli/v2/cmd/ds3-composer@latest` — following the previous command left a stale or unusable binary, since the guide invokes `ds3-composer` from that point on. The prebuilt release binaries are unaffected.
