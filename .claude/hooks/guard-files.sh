#!/usr/bin/env bash
# Dosya araclari korumasi (Read, Edit, Write, MultiEdit, NotebookEdit, Grep, Glob).
#   PreToolUse : repo disi yollar, .env, dbhub.toml, ai-sessions/ yazma, ayar degisikligi
#   PostToolUse: .claude/hooks/ degisince test-hooks.sh hatirlatmasi

set -uo pipefail
source "$(dirname "$0")/lib/common.sh"

input="$(cat)"
event="$(jq -r '.hook_event_name // ""' <<<"$input")"
tool="$(jq -r '.tool_name // ""' <<<"$input")"
cwd="$(jq -r '.cwd // empty' <<<"$input")"
cwd="${cwd:-$PROJECT_DIR}"
raw="$(jq -r '.tool_input | (.file_path // .notebook_path // .path // "")' <<<"$input")"
pattern="$(jq -r '.tool_input.pattern // ""' <<<"$input")"

deny() {
  jq -n --arg r "guard-files: $1" \
    '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: $r}}'
  exit 0
}
ask() {
  jq -n --arg r "guard-files: $1" \
    '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "ask", permissionDecisionReason: $r}}'
  exit 0
}

path="$(normalize_path "${raw:-.}" "$cwd")"
rel="${path#"$PROJECT_DIR"/}"
name="$(basename "$path")"

if [ "$event" = "PostToolUse" ]; then
  case "$rel" in
    .claude/hooks/*)
      jq -n '{hookSpecificOutput: {hookEventName: "PostToolUse",
        additionalContext: ".claude/hooks/ altinda bir dosya degisti. Devam etmeden once host uzerinde .claude/hooks/test-hooks.sh calistir."}}'
      ;;
  esac
  exit 0
fi

writes=0
case "$tool" in Edit|Write|MultiEdit|NotebookEdit) writes=1 ;; esac

# 1) Repo disi
if ! is_under "$path" "$PROJECT_DIR"; then
  if [ "$writes" -eq 0 ] && is_read_allowed_outside "$path"; then exit 0; fi
  deny "Repo disindaki yola erisim yok: $raw. Yalnizca bu projenin icinde calis."
fi
# Glob deseninin kendisi repo disini gosteriyorsa
case "$pattern" in
  /*|"~"*|*../*) [ "$tool" = "Glob" ] && deny "Glob deseni repo disini gosteremez: $pattern" ;;
esac

# 2) Gizli dosyalar (tum araclar)
case "$name" in
  .env.example) ;;
  .env|.env.*) deny ".env okunmaz ve yazilmaz. Ornek degerler icin .env.example kullan." ;;
  dbhub.toml) deny "dbhub.toml baglanti bilgisi icerir. Ornek: dbhub.example.toml." ;;
  mask-terms.txt) deny "mask-terms.txt yerel ve gizlidir." ;;
esac

# 3) ai-sessions/ degistirilemez
if [ "$writes" -eq 1 ]; then
  case "$rel" in
    ai-sessions|ai-sessions/*) deny "ai-sessions/ altindaki export'lar degistirilemez." ;;
  esac
  case "$rel" in
    .claude/settings.json|.claude/settings.local.json)
      ask "Claude Code ayarlari (hook kayitlari dahil) degisiyor; kullanici onayi gerekli." ;;
  esac
fi

exit 0
