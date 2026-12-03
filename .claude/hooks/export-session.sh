#!/usr/bin/env bash
# SessionEnd: ana transcript'i ve subagents/ altindaki konusmalari maskeleyerek
# ai-sessions/<session_id>/ altina salt okunur olarak yazar. Asla oturumu engellemez.

set -uo pipefail
source "$(dirname "$0")/lib/common.sh"

input="$(cat)"
sid="$(jq -r '.session_id // empty' <<<"$input")"
tp="$(expand_tilde "$(jq -r '.transcript_path // empty' <<<"$input")")"

[ -n "$sid" ] && [ -f "$tp" ] || exit 0

export_main "$sid" "$tp"
sweep_subagents "$sid" "$tp"
exit 0
