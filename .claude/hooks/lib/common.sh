#!/usr/bin/env bash
# Ortak yardımcılar. bash 3.2 (macOS) ile uyumlu tutulur: associative array, mapfile, ${x,,} yok.

HOOK_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LIB_DIR="$HOOK_DIR/lib"

# Proje kökü: Claude Code CLAUDE_PROJECT_DIR verir; yoksa hooks dizininden türetilir.
PROJECT_DIR="${CLAUDE_PROJECT_DIR:-$(cd "$HOOK_DIR/../.." && pwd)}"
SESSIONS_DIR="$PROJECT_DIR/ai-sessions"
TERMS_FILE="$HOOK_DIR/mask-terms.txt"

# Yolu mutlak ve normal hale getirir (dosyanın var olması gerekmez).
# $1: yol, $2: göreli yollar için taban dizin
normalize_path() {
  local p="$1" base="${2:-$PWD}"
  case "$p" in
    "~") p="$HOME" ;;
    "~/"*) p="$HOME/${p#\~/}" ;;
    '$HOME') p="$HOME" ;;
    '$HOME/'*) p="$HOME/${p#\$HOME/}" ;;
    '${HOME}') p="$HOME" ;;
    '${HOME}/'*) p="$HOME/${p#\$\{HOME\}/}" ;;
  esac
  case "$p" in
    /*) ;;
    *) p="$base/$p" ;;
  esac
  local IFS='/' part out=""
  local -a parts stack
  read -r -a parts <<<"$p"
  stack=()
  for part in "${parts[@]}"; do
    case "$part" in
      ""|".") ;;
      "..") [ "${#stack[@]}" -gt 0 ] && unset "stack[$((${#stack[@]}-1))]" ;;
      *) stack+=("$part") ;;
    esac
  done
  for part in "${stack[@]}"; do out="$out/$part"; done
  printf '%s\n' "${out:-/}"
}

# $1 yolu $2 dizininin içinde (ya da kendisi) mi?
is_under() {
  local p="$1" dir="$2"
  [ "$p" = "$dir" ] && return 0
  case "$p" in "$dir"/*) return 0 ;; esac
  return 1
}

# Repo dışında okunmasına izin verilen yerler (sadece okuma araçları için).
# Go modül önbelleği: Laravel Go'nun sürüme özel dokümanı burada.
go_mod_cache() {
  local c=""
  if command -v go >/dev/null 2>&1; then c="$(go env GOMODCACHE 2>/dev/null)"; fi
  printf '%s\n' "${c:-$HOME/go/pkg/mod}"
}

is_read_allowed_outside() {
  local p="$1"
  is_under "$p" "$(go_mod_cache)" && return 0
  is_under "$p" "$HOME/.claude/projects" && return 0   # Claude Code'un kendi tool-result dosyaları
  case "$p" in /tmp/claude*|/private/tmp/claude*) return 0 ;; esac
  return 1
}

file_hash() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1
  else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

expand_tilde() {
  case "$1" in "~/"*) printf '%s\n' "$HOME/${1#\~/}" ;; *) printf '%s\n' "$1" ;; esac
}

# Transcript'i maskeleyerek JSONL olarak yazar. Ayrıştırılamayan satırlar
# {"_unparsed": "..."} olarak saklanır ve onlar da maskelenir.
mask_jsonl() {
  local in="$1" out="$2" terms="$TERMS_FILE"
  [ -f "$terms" ] || terms="/dev/null"
  jq -cR -L "$LIB_DIR" --rawfile terms "$terms" '
    include "mask";
    ($terms | split("\n") | map(gsub("^\\s+|\\s+$"; "")) | map(select(length > 0 and (startswith("#") | not)))) as $t
    | (fromjson? // {"_unparsed": .}) | mask($t)
  ' "$in" >"$out"
}

render_txt() {
  jq -r -L "$LIB_DIR" 'include "render"; render' "$1" >"$2"
}

# Dizinde base(.N).ext sürümlerinden biri $1 ile aynı içeriğe sahipse 0 döner.
same_version_exists() {
  local tmp="$1" dir="$2" base="$3" ext="$4" h f
  h="$(file_hash "$tmp")"
  for f in "$dir/$base.$ext" "$dir/$base".*."$ext"; do
    [ -f "$f" ] || continue
    [ "$(file_hash "$f")" = "$h" ] && return 0
  done
  return 1
}

# Bir sonraki boş sürüm son ekini yazar: "" (ilk), ".2", ".3", ...
next_suffix() {
  local dir="$1" base="$2" ext="$3" n=2
  [ -e "$dir/$base.$ext" ] || { printf '\n'; return; }
  while [ -e "$dir/$base.$n.$ext" ]; do n=$((n + 1)); done
  printf '.%s\n' "$n"
}

# Dosyayı hedefe taşır ve salt okunur yapar. Var olan dosyanın üzerine asla yazmaz.
place_readonly() {
  local src="$1" dest="$2"
  if [ -e "$dest" ]; then rm -f "$src"; echo "ai-sessions: $dest zaten var, dokunulmadı" >&2; return 1; fi
  mv "$src" "$dest" && chmod 444 "$dest"
}

# Bir transcript'i (ana ya da subagent) dir/base adıyla export eder.
# raw.jsonl + main.txt çifti aynı sürüm son ekini paylaşır.
export_transcript() {
  local transcript="$1" dir="$2" raw_base="$3" txt_base="$4"
  local tmp_raw tmp_txt suffix
  mkdir -p "$dir"
  tmp_raw="$(mktemp "$dir/.raw.XXXXXX")" || return 1
  if ! mask_jsonl "$transcript" "$tmp_raw"; then
    rm -f "$tmp_raw"; echo "ai-sessions: maskeleme başarısız: $transcript" >&2; return 1
  fi
  if same_version_exists "$tmp_raw" "$dir" "$raw_base" "jsonl"; then
    rm -f "$tmp_raw"; return 0
  fi
  suffix="$(next_suffix "$dir" "$raw_base" "jsonl")"
  tmp_txt="$(mktemp "$dir/.txt.XXXXXX")" || { rm -f "$tmp_raw"; return 1; }
  render_txt "$tmp_raw" "$tmp_txt" || echo "ai-sessions: txt üretilemedi: $transcript" >&2
  place_readonly "$tmp_raw" "$dir/$raw_base$suffix.jsonl"
  place_readonly "$tmp_txt" "$dir/$txt_base$suffix.txt"
}

export_main() {
  local sid="$1" transcript="$2"
  export_transcript "$transcript" "$SESSIONS_DIR/$sid" "raw" "main"
}

export_agent() {
  local sid="$1" aid="$2" transcript="$3"
  export_transcript "$transcript" "$SESSIONS_DIR/$sid/agents" "$aid" "$aid"
}

# <transcript>.jsonl'in yanındaki <session>/subagents/agent-*.jsonl dosyalarını export eder.
sweep_subagents() {
  local sid="$1" transcript="$2" sub f aid
  sub="${transcript%.jsonl}/subagents"
  [ -d "$sub" ] || return 0
  for f in "$sub"/agent-*.jsonl; do
    [ -f "$f" ] || continue
    aid="$(basename "$f" .jsonl)"; aid="${aid#agent-}"
    export_agent "$sid" "$aid" "$f"
  done
}
