# Fork notes: Echo Show 5 as a Jarvis terminal

Branch `echo-jarvis` is TECHO5 v1.6.64 plus:

1. `realtime`: send `activityStart` when a follow-up turn reuses the Gemini session.
2. `display`: hide "NO HOME ASSISTANT" when the address points at the Jarvis MCP route.

`compila_fork.sh [branch]` builds the ARM binary in Docker (golang:1.27). Installing it on the device
is done with the owner's `rc.local` hook, which bind-mounts it over `/usr/local/bin/techo5`.

No keys, tokens or passwords belong in this repository.
