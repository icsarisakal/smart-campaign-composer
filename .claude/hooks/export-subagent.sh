#!/usr/bin/env bash
# SubagentStop: biten subagent'in transcript'ini ai-sessions/<session_id>/agents/ altina yazar.
# Claude Code'un kendi ic ajanlari (agent_type bos) atlanir. Subagent'i asla durdurmaz.

set -uo pipefail
source "$(dirname "$0")/lib/common.sh"

input="$(cat)"
sid="$(jq -r '.session_id // empty' <<<"$input")"
aid="$(jq -r '.agent_id // empty' <<<"$input")"
atype="$(jq -r '.agent_type // empty' <<<"$input")"
atp="$(expand_tilde "$(jq -r '.agent_transcript_path // empty' <<<"$input")")"

[ -n "$sid" ] && [ -n "$aid" ] && [ -n "$atype" ] && [ -f "$atp" ] || exit 0

export_agent "$sid" "$aid" "$atp"
exit 0
