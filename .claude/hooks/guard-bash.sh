#!/usr/bin/env bash
# PreToolUse(Bash) korumasi.
# Desen eslestirmesidir, tam koruma degildir. Engelleme yonunde hata yapar:
# yasak bir ifadeyi yalnizca ANAN zararsiz komutlari da engeller.
# Yakalamadigi bilinen bicimler test-hooks.sh icinde "gap" satirlariyla listelidir.

set -uo pipefail
source "$(dirname "$0")/lib/common.sh"

input="$(cat)"
cmd="$(jq -r '.tool_input.command // ""' <<<"$input")"
cwd="$(jq -r '.cwd // empty' <<<"$input")"
cwd="${cwd:-$PROJECT_DIR}"
[ -n "$cmd" ] || exit 0

# Satir sonlari ve tab'lar tek bosluga indirilir.
norm="$(printf '%s' "$cmd" | tr '\n\t' '  ' | tr -s ' ')"

deny() { echo "guard-bash: $1" >&2; exit 2; }
ask() {
  jq -n --arg r "guard-bash: $1" \
    '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "ask", permissionDecisionReason: $r}}'
  exit 0
}
# Oniguruma regex (jq) ile eslestirme; macOS/BSD grep farklarindan kacinmak icin.
m() { jq -ne --arg c "$norm" --arg re "$1" '$c | test($re)' >/dev/null 2>&1; }

GIT='\bgit\b[^|;&]*'

# 1) Gecmisi yeniden yazan git komutlari: kesin yasak
m "${GIT}\\b(rebase|filter-branch|filter-repo)\\b" && deny "rebase / filter-branch yasak. Gecmisi yeniden yazma; duzeltmeyi yeni commit ile yap."
m "${GIT}(--squash\\b|--fixup\\b|\\bsquash\\b)"     && deny "squash / fixup yasak."
m "${GIT}\\bcommit\\b[^|;&]*--amend\\b"             && deny "commit --amend yasak. Yeni bir commit at."
m "${GIT}\\bpush\\b[^|;&]*(\\s-[a-zA-Z]*f\\b|--force|\\s\\+[^\\s]+)" && deny "force push yasak."
m "${GIT}\\breset\\b[^|;&]*--hard\\b"               && deny "reset --hard yasak."

# 2) Push ve merge yalnizca insan onayiyla
m "${GIT}\\bpush\\b"                  && ask "push yalnizca insan onayiyla yapilir."
m "${GIT}\\bmerge\\b"                 && ask "merge yalnizca insan onayiyla yapilir."
m "\\bgh\\b[^|;&]*\\bpr\\b[^|;&]*\\bmerge\\b" && ask "PR merge yalnizca insan onayiyla yapilir."

# 3) .env: adini anan her komut (.env.example haric)
no_example="$(printf '%s' "$norm" | sed 's/\.env\.example//g')"
jq -ne --arg c "$no_example" '$c | test("(^|[^A-Za-z0-9_])\\.env\\b")' >/dev/null 2>&1 \
  && deny ".env'e Bash ile dokunulmaz. Degerler uygulama tarafindan okunur; ornek icin .env.example."
m "(^|[^A-Za-z0-9_.])dbhub\\.toml\\b" && deny "dbhub.toml baglanti bilgisi icerir; Bash ile okunmaz."

# 4) Ortam degiskenlerini yazdiran komutlar
m "\\bprintenv\\b" && deny "Ortam degiskenleri yazdirilmaz."
m "(^|[;&|(]\\s*|\\s)env\\s*($|[;&|)>])" && deny "Ortam degiskenleri yazdirilmaz."
m "(^|[;&|(]\\s*)(export\\s+-p|declare\\s+-x|set)\\s*($|[;&|)>])" && deny "Ortam degiskenleri yazdirilmaz."
m "\\bcompgen\\s+-e\\b|/proc/[^\\s]*/environ" && deny "Ortam degiskenleri yazdirilmaz."
m "\\bdocker(-compose|\\s+compose)\\b[^|;&]*\\bconfig\\b" && deny "docker compose config ortami yazdirir; calistirma."
m "\\bdocker\\b[^|;&]*\\binspect\\b" && deny "docker inspect ortam degiskenlerini gosterir; calistirma."

# 5) Repo kokunden ozyinelemeli arama (.env icerigini adini anmadan okuyabilir)
m "\\b(grep|egrep|fgrep)\\b[^|;&]*\\s-[a-zA-Z]*[rR][a-zA-Z]*\\b[^|;&]*\\s(\\.|\\./|/)($|\\s|[;&|])" \
  && deny "Repo kokunden ozyinelemeli grep yapma. Dizin ver (ornegin ./segment) ya da Grep aracini kullan."

# 6) ai-sessions/ degistirilemez
if m "ai-sessions"; then
  m "\\b(rm|rmdir|mv|cp|chmod|chown|chflags|touch|tee|truncate|ln|install|dd|rsync|unlink|shred)\\b|\\bsed\\s+[^|;&]*-i|\\bperl\\s+-[a-zA-Z]*i|>|\\bgit\\s+(rm|mv|checkout|restore|clean|stash|reset)\\b" \
    && deny "ai-sessions/ altindaki export'lar degistirilemez, silinemez, tasinamaz."
fi

# 7) Hook ve ayarlari devre disi birakma girisimleri
if m "\\.claude/(hooks|settings)"; then
  m "\\b(rm|rmdir|mv|chmod|chown|truncate|ln|unlink|shred)\\b|\\bsed\\s+[^|;&]*-i|>\\s*[^&]" \
    && deny ".claude/hooks ve ayarlar Bash ile degistirilmez. Gerekirse Edit araci + test-hooks.sh."
fi
m "CLAUDE_CODE_DISABLE|disableAllHooks" && deny "Hook'lari devre disi birakma girisimi."

# 8) Repo disindaki yollar (diger projeler). Go modul onbellegi okumaya aciktir.
paths="$(jq -rn --arg c "$norm" '
  $c | [scan("(?:~|\\$HOME|\\$\\{HOME\\})(?:/[^\\s\"'"'"'`;|&()<>]*)?|/(?:Users|home|Volumes|mnt|srv|opt|var/www)/[^\\s\"'"'"'`;|&()<>]*|(?<![\\w./-])\\.\\.(?:/[^\\s\"'"'"'`;|&()<>]*)?")]
  | .[]' 2>/dev/null)"
if [ -n "$paths" ]; then
  while IFS= read -r p; do
    [ -n "$p" ] || continue
    abs="$(normalize_path "$p" "$cwd")"
    is_under "$abs" "$PROJECT_DIR" && continue
    is_under "$abs" "$(go_mod_cache)" && continue
    deny "Repo disindaki yola erisim yok: $p. Yalnizca bu projenin icinde calis."
  done <<<"$paths"
fi

exit 0
