# Sudo-Only Discussion

## Problem
Non-sudo mode (TCP sweep) found 2 of 18 devices. Effectively useless.

## Proposal
Make netboop sudo-only. Remove TCP fallback.

## What to remove
- `internal/network/tcp_sweep.go`
- `--fast` flag (becomes default behavior)
- Fallback detection logic in `scanner.go`

## What to add
- Early privilege check, exit with "requires sudo" message

## Trade-off
- Lose: non-sudo fallback (rarely useful)
- Gain: simpler code, no misleading partial results
