#!/usr/bin/env bash
# SessionStart: SessionEnd calismadan kapanan (terminal kapatildi, surec olduruldu)
# onceki session'lari export eder. Bu projenin transcript dizinine bakar.
# Son 10 dakikada degismis transcript'ler (paralel calisan session olabilir) atlanir.

set -uo pipefail
source "$(dirname "$0")/lib/common.sh"

MAX_PER_START=20

input="$(cat)"
current="$(jq -r '.session_id // empty' <<<"$input")"
tp="$(expand_tilde "$(jq -r '.transcript_path // empty' <<<"$input")")"
[ -n "$tp" ] || exit 0
dir="$(dirname "$tp")"
[ -d "$dir" ] || exit 0

count=0
for f in "$dir"/*.jsonl; do
  [ -f "$f" ] || continue
  sid="$(basename "$f" .jsonl)"
  [ "$sid" = "$current" ] && continue
  [ -e "$SESSIONS_DIR/$sid/raw.jsonl" ] && continue
  [ -n "$(find "$f" -mmin -10 2>/dev/null)" ] && continue
  export_main "$sid" "$f"
  sweep_subagents "$sid" "$f"
  count=$((count + 1))
  [ "$count" -ge "$MAX_PER_START" ] && break
done

[ "$count" -gt 0 ] && echo "ai-sessions: $count onceki session export edildi."
exit 0
