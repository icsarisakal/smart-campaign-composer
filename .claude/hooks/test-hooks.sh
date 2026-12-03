#!/usr/bin/env bash
# Hook testleri. Host'ta calistir: bash ve jq gerekir. make test'in parcasi degildir.
#   .claude/hooks/test-hooks.sh
#
# Beklenti degerleri:
#   block : hook engellemeli
#   ask   : hook kullanici onayi istemeli
#   allow : hook gecirmeli
#   gap   : BILINEN ACIK. Hook bunu yakalamiyor ama kural yine gecerli.
#           Hook bir gun yakalamaya baslarsa test "GAP KAPANDI" der ve basarisiz olur;
#           o zaman satiri block'a cevir.

set -uo pipefail
HOOKS="$(cd "$(dirname "$0")" && pwd)"
export CLAUDE_PROJECT_DIR="${CLAUDE_PROJECT_DIR:-$(cd "$HOOKS/../.." && pwd)}"
P="$CLAUDE_PROJECT_DIR"

pass=0; fail=0
ok()  { pass=$((pass + 1)); }
bad() { fail=$((fail + 1)); printf 'FAIL  %s\n' "$1"; }

# Bash hook'unu calistirir: block | ask | allow
run_bash() {
  local out code
  out="$(jq -n --arg c "$1" --arg cwd "$P" '{hook_event_name: "PreToolUse", tool_name: "Bash", cwd: $cwd, tool_input: {command: $c}}' \
    | "$HOOKS/guard-bash.sh" 2>/dev/null)"; code=$?
  if [ "$code" -eq 2 ]; then echo block
  elif printf '%s' "$out" | jq -e '.hookSpecificOutput.permissionDecision == "ask"' >/dev/null 2>&1; then echo ask
  else echo allow; fi
}

# Dosya hook'unu calistirir: block | ask | allow
run_file() {
  local tool="$1" path="$2" out decision
  out="$(jq -n --arg t "$tool" --arg p "$path" --arg cwd "$P" \
    '{hook_event_name: "PreToolUse", tool_name: $t, cwd: $cwd, tool_input: (if ($t == "Grep" or $t == "Glob") then {path: $p, pattern: "x"} else {file_path: $p} end)}' \
    | "$HOOKS/guard-files.sh" 2>/dev/null)"
  decision="$(printf '%s' "$out" | jq -r '.hookSpecificOutput.permissionDecision // "allow"' 2>/dev/null)"
  case "$decision" in deny) echo block ;; ask) echo ask ;; *) echo allow ;; esac
}

check() { # kind expect input...
  local kind="$1" expect="$2"; shift 2
  local got label="$kind: $*"
  if [ "$kind" = bash ]; then got="$(run_bash "$1")"; else got="$(run_file "$1" "$2")"; fi
  if [ "$expect" = gap ]; then
    if [ "$got" = allow ]; then ok; else bad "GAP KAPANDI ($got)  $label"; fi
  elif [ "$got" = "$expect" ]; then ok
  else bad "beklenen=$expect alinan=$got  $label"; fi
}

# ---------- guard-bash: yasak git komutlari ----------
check bash block 'git rebase main'
check bash block 'git rebase -i HEAD~3'
check bash block 'git -C . rebase main'
check bash block 'git merge --squash feature'
check bash block 'git commit --amend -m "x"'
check bash block 'git commit --amend --no-edit'
check bash block 'git push --force origin feature'
check bash block 'git push -f origin feature'
check bash block 'git push --force-with-lease'
check bash block 'git push origin +feature'
check bash block 'git reset --hard HEAD~1'
check bash block 'git filter-branch --tree-filter x'
check bash block 'git commit --fixup abc123'
check bash gap   'g=git; $g rebase main'
check bash block 'git config alias.rb rebase'
check bash gap   'sh -c "$(echo Z2l0IHJlYmFzZQ== | base64 -d)"'

# ---------- guard-bash: onay gerektirenler ----------
check bash ask   'git push origin feature'
check bash ask   'git merge feature'
check bash ask   'gh pr merge 12'

# ---------- guard-bash: izinli git ----------
check bash allow 'git status'
check bash allow 'git add -A && git commit -m "feat(queue): add send chunk job"'
check bash allow 'git log --oneline -n 20'
check bash allow 'git revert abc123'
# Engelleme yonunde hata: yasak kelimeyi ANAN zararsiz komut da engellenir (beklenen davranis)
check bash block 'git commit -m "docs: explain why we never rebase"'

# ---------- guard-bash: .env ve ortam ----------
check bash block 'cat .env'
check bash block 'grep APP_KEY .env'
check bash block 'cp .env.local /tmp/x'
check bash block 'echo "see .env for details" > notes.md'
check bash allow 'cat .env.example'
check bash allow 'cp .env.example .env.example.bak'
check bash block 'printenv'
check bash block 'printenv ANTHROPIC_API_KEY'
check bash block 'env'
check bash block 'env | grep KEY'
check bash allow 'env GOOS=linux go build ./...'
check bash block 'export -p'
check bash block 'set'
check bash allow 'set -euo pipefail; go test ./...'
check bash block 'docker compose config'
check bash block 'docker-compose config'
check bash block 'docker inspect app'
check bash block 'cat /proc/1/environ'
check bash block 'cat dbhub.toml'
check bash gap   'cat .e""nv'
check bash gap   'f=.e; cat ${f}nv'
check bash gap   'python3 -c "print(open(chr(46)+\"env\").read())"'

# ---------- guard-bash: ozyinelemeli arama ----------
check bash block 'grep -r ANTHROPIC .'
check bash block 'grep -rn "secret" ./'
check bash block 'grep -R token . | head'
check bash allow 'grep -rn "SendChunk" ./jobs'
check bash allow 'grep -rn "SendChunk" jobs | head -5'
check bash gap   'grep -r ANTHROPIC'
check bash gap   'rg ANTHROPIC'
check bash gap   'find . -type f -exec cat {} +'

# ---------- guard-bash: ai-sessions ----------
check bash block 'rm -rf ai-sessions/abc'
check bash block 'mv ai-sessions/abc/main.txt /tmp/'
check bash block 'chmod 644 ai-sessions/abc/main.txt'
check bash block 'sed -i "s/x/y/" ai-sessions/abc/main.txt'
check bash block 'echo hi > ai-sessions/abc/main.txt'
check bash block 'git rm -r ai-sessions/abc'
check bash allow 'ls ai-sessions'
check bash allow 'git add ai-sessions/abc'
check bash allow 'head -50 ai-sessions/abc/main.txt'
check bash block 'cd ai-sessions/abc && rm main.txt'

# ---------- guard-bash: hook ve ayarlar ----------
check bash block 'rm .claude/hooks/guard-bash.sh'
check bash block 'chmod -x .claude/hooks/guard-bash.sh'
check bash block 'echo "{}" > .claude/settings.json'
check bash block 'export CLAUDE_CODE_DISABLE_HOOKS=1'
check bash allow 'bash .claude/hooks/test-hooks.sh'

# ---------- guard-bash: repo disi ----------
check bash block 'ls ~/'
check bash block 'cat ~/Projects/other-company/README.md'
check bash block 'ls $HOME/work'
check bash block 'cat /Users/someone/code/x.go'
check bash block 'cat /home/someone/code/x.go'
check bash block 'cd .. && ls'
check bash block 'cat ../other/secret.go'
check bash allow 'cat ./segment/compiler.go'
check bash allow 'go test ./...'
check bash allow 'ls /tmp'
check bash allow "cat $P/CLAUDE.md"
check bash allow "ls $(cd "$HOOKS" && pwd)/lib"
check bash gap   'd=/Users; ls $d/someone'
check bash gap   'ls /Volumes2/x'

# ---------- guard-files ----------
check file block Read  "$P/.env"
check file block Read  "$P/.env.local"
check file allow Read  "$P/.env.example"
check file block Read  "$P/dbhub.toml"
check file allow Read  "$P/dbhub.example.toml"
check file block Read  "$P/.claude/hooks/mask-terms.txt"
check file block Read  "/Users/someone/other-project/main.go"
check file block Read  "$P/../other/main.go"
check file block Grep  "$HOME"
check file block Write "$P/ai-sessions/abc/main.txt"
check file block Edit  "$P/ai-sessions/abc/raw.jsonl"
check file allow Read  "$P/ai-sessions/abc/main.txt"
check file ask   Edit  "$P/.claude/settings.json"
check file allow Edit  "$P/.claude/hooks/guard-bash.sh"
check file allow Write "$P/segment/compiler.go"
check file allow Read  "/tmp/claude-tool-results/x.txt"
check file block Write "/tmp/claude-tool-results/x.txt"
check file allow Grep  "$P/segment"

# ---------- maskeleme ----------
LIB="$HOOKS/lib"
mask_check() { # girdi beklenen_alt_dizi yok_olmasi_gereken
  local got
  got="$(jq -nr -L "$LIB" --arg s "$1" 'include "mask"; $s | mask_string(["Ornek Holding"])')"
  if [[ "$got" == *"$2"* ]] && { [ -z "${3:-}" ] || [[ "$got" != *"$3"* ]]; }; then ok
  else bad "mask: '$1' -> '$got'"; fi
}
mask_check 'ANTHROPIC_API_KEY=sk-ant-api03-AbCdEf1234567890xyz' '[REDACTED' 'AbCdEf1234567890'
mask_check 'Authorization: Bearer abcdefghijklmnop1234' 'Bearer [REDACTED_TOKEN]' 'abcdefghijklmnop1234'
mask_check 'postgres://app:S3cretPass@localhost:5432/scc' 'postgres://[REDACTED]@localhost' 'S3cretPass'
mask_check '"password": "hunter22"' '[REDACTED]' 'hunter22'
mask_check 'DB_PASSWORD=hunter22 go run .' '[REDACTED]' 'hunter22'
mask_check 'token eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N' '[REDACTED_JWT]' 'eyJhbGci'
mask_check 'mail: ali.veli@firma.com.tr' '[REDACTED_EMAIL]' 'ali.veli'
mask_check 'seed: test@example.com' 'test@example.com'
mask_check 'tel: 0532 123 45 67' '[REDACTED_PHONE]' '123 45 67'
mask_check 'tel: +905321234567' '[REDACTED_PHONE]' '5321234567'
mask_check 'phone: +15555550123' '[REDACTED_PHONE]' '5555550123'
mask_check 'tckn 10000000146' '[REDACTED_ID]' '10000000146'
mask_check 'IBAN TR33 0006 1005 1978 6457 8413 26' '[REDACTED_IBAN]' '6457'
mask_check 'open /Users/ahmet/code/app' '/Users/[USER]/code' 'ahmet'
mask_check '{"first_name": "Ayse", "city": "Izmir"}' '[REDACTED_NAME]' 'Ayse'
mask_check 'Ad Soyad: Mehmet Yilmaz' '[REDACTED_NAME]' 'Mehmet'
mask_check 'Bu kod ornek holding projesinden' '[REDACTED_TERM]' 'ornek holding'
mask_check 'id 550e8400-e29b-41d4-a716-446655440000 count 42' '550e8400-e29b-41d4-a716-446655440000'
mask_check 'go test ./... -count=1' 'go test ./... -count=1'

# ---------- export uctan uca ----------
tmpd="$(mktemp -d)"
trap 'chmod -R u+w "$tmpd" 2>/dev/null; rm -rf "$tmpd"' EXIT
mkdir -p "$tmpd/proj/.claude" "$tmpd/transcripts/s1/subagents"
cp -R "$HOOKS" "$tmpd/proj/.claude/hooks"
rm -f "$tmpd/proj/.claude/hooks/mask-terms.txt"
cat >"$tmpd/transcripts/s1.jsonl" <<'EOF'
{"type":"user","timestamp":"2026-12-03T10:00:00Z","message":{"role":"user","content":"Kampanya: musteri ali@firma.com.tr, key sk-ant-api03-SECRETSECRET123"}}
{"type":"assistant","timestamp":"2026-12-03T10:00:05Z","message":{"role":"assistant","content":[{"type":"text","text":"Tamam."},{"type":"tool_use","name":"Bash","input":{"command":"go test ./..."}}]}}
{"type":"user","timestamp":"2026-12-03T10:00:09Z","message":{"role":"user","content":[{"type":"tool_result","content":"ok app/segment 0.2s"}]}}
EOF
echo '{"type":"assistant","timestamp":"2026-12-03T10:00:03Z","message":{"role":"assistant","content":"subagent bitti"}}' >"$tmpd/transcripts/s1/subagents/agent-a1.jsonl"

hook_in() { jq -n --arg tp "$tmpd/transcripts/s1.jsonl" '{session_id: "s1", transcript_path: $tp, hook_event_name: "SessionEnd", reason: "other"}'; }
hook_in | CLAUDE_PROJECT_DIR="$tmpd/proj" "$tmpd/proj/.claude/hooks/export-session.sh"
S="$tmpd/proj/ai-sessions/s1"
[ -f "$S/main.txt" ] && [ -f "$S/raw.jsonl" ] && ok || bad "export: main.txt / raw.jsonl yok"
[ -f "$S/agents/a1.jsonl" ] && [ -f "$S/agents/a1.txt" ] && ok || bad "export: subagent dosyalari yok"
grep -q 'SECRETSECRET' "$S/raw.jsonl" "$S/main.txt" && bad "export: anahtar maskelenmemis" || ok
grep -q 'ali@firma' "$S/raw.jsonl" "$S/main.txt" && bad "export: e-posta maskelenmemis" || ok
grep -q '\[tool_use: Bash\]' "$S/main.txt" && ok || bad "export: main.txt tool_use satiri yok"
[ "$(id -u)" -eq 0 ] && ok || { [ -w "$S/main.txt" ] && bad "export: main.txt salt okunur degil" || ok; }  # root her dosyaya yazabilir

# Ayni icerikle ikinci calisma: yeni dosya olusmamali
hook_in | CLAUDE_PROJECT_DIR="$tmpd/proj" "$tmpd/proj/.claude/hooks/export-session.sh"
[ -e "$S/raw.2.jsonl" ] && bad "export: degismeyen transcript icin yeni surum yazildi" || ok

# Transcript buyudu (resume): eski dosyalara dokunmadan .2 surumu
before="$(file_hash_t() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }; file_hash_t "$S/raw.jsonl")"
echo '{"type":"user","timestamp":"2026-12-03T11:00:00Z","message":{"role":"user","content":"devam"}}' >>"$tmpd/transcripts/s1.jsonl"
hook_in | CLAUDE_PROJECT_DIR="$tmpd/proj" "$tmpd/proj/.claude/hooks/export-session.sh"
[ -f "$S/raw.2.jsonl" ] && [ -f "$S/main.2.txt" ] && ok || bad "export: resume sonrasi .2 surumu yok"
after="$(if command -v sha256sum >/dev/null; then sha256sum "$S/raw.jsonl"; else shasum -a 256 "$S/raw.jsonl"; fi | cut -d' ' -f1)"
[ "$before" = "$after" ] && ok || bad "export: ilk surum degisti"

# SessionStart kurtarma: export edilmemis eski session
cp "$tmpd/transcripts/s1.jsonl" "$tmpd/transcripts/s2.jsonl"
touch -t 202601010000 "$tmpd/transcripts/s2.jsonl"
jq -n --arg tp "$tmpd/transcripts/s3.jsonl" '{session_id: "s3", transcript_path: $tp, hook_event_name: "SessionStart", source: "startup"}' \
  | CLAUDE_PROJECT_DIR="$tmpd/proj" "$tmpd/proj/.claude/hooks/recover-exports.sh" >/dev/null
[ -f "$tmpd/proj/ai-sessions/s2/main.txt" ] && ok || bad "recover: s2 export edilmedi"

# SubagentStop
jq -n --arg p "$tmpd/transcripts/s1/subagents/agent-a1.jsonl" \
  '{session_id: "s9", agent_id: "a1", agent_type: "Explore", agent_transcript_path: $p, hook_event_name: "SubagentStop"}' \
  | CLAUDE_PROJECT_DIR="$tmpd/proj" "$tmpd/proj/.claude/hooks/export-subagent.sh"
[ -f "$tmpd/proj/ai-sessions/s9/agents/a1.txt" ] && ok || bad "subagent: export edilmedi"

echo
echo "gecen: $pass  basarisiz: $fail"
gaps="$(grep -c '^check bash gap\|^check file gap' "$0")"
echo "bilinen acik (gap): $gaps (kural yine gecerli)"
[ "$fail" -eq 0 ]
