# Maskelenmiş transcript JSONL'ini okunabilir metne çevirir (main.txt).

def _clip($n): if length > $n then .[0:$n] + "\n… [\(length - $n) karakter kesildi]" else . end;

def _result_text:
  if type == "string" then .
  elif type == "array" then map(if .type == "text" then .text else "[\(.type // "?")]" end) | join("\n")
  elif . == null then ""
  else tojson end;

def _blocks:
  if type == "string" then .
  elif type == "array" then
    map(
      if .type == "text" then .text
      elif .type == "thinking" then "[thinking]\n" + (.thinking // "")
      elif .type == "tool_use" then "[tool_use: \(.name)] " + ((.input | tojson) | _clip(3000))
      elif .type == "tool_result" then
        "[tool_result\(if .is_error then " · error" else "" end)]\n" + ((.content | _result_text) | _clip(4000))
      elif .type == "image" then "[image]"
      else "[\(.type // "?")]" end
    ) | join("\n")
  elif . == null then ""
  else tojson end;

def render:
  select(type == "object" and (.type == "user" or .type == "assistant") and (.message != null))
  | "=== \(.type | ascii_upcase)\(if .isSidechain then " (sidechain)" else "" end) · \(.timestamp // "-") ===\n"
    + (.message.content | _blocks) + "\n";
