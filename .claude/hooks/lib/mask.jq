# Gizli değer ve kişi verisi maskeleme (Oniguruma regex).
# Desen tabanlıdır, her şeyi yakalayamaz. Yeni bir desen eklersen test-hooks.sh'e de örnek ekle.

def _esc: gsub("(?<c>[.*+?^${}()|\\[\\]\\\\/-])"; "\\\(.c)");

def _secrets:
  gsub("sk-ant-[A-Za-z0-9_\\-]{8,}"; "[REDACTED_API_KEY]")
  | gsub("\\b(?:sk|pk|rk)_(?:live|test)_[A-Za-z0-9]{8,}"; "[REDACTED_API_KEY]")
  | gsub("\\bsk-[A-Za-z0-9_\\-]{20,}"; "[REDACTED_API_KEY]")
  | gsub("\\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}|\\bgithub_pat_[A-Za-z0-9_]{20,}"; "[REDACTED_TOKEN]")
  | gsub("\\bxox[abprs]-[A-Za-z0-9-]{10,}"; "[REDACTED_TOKEN]")
  | gsub("\\bAKIA[0-9A-Z]{16}\\b"; "[REDACTED_AWS_KEY]")
  | gsub("\\bAIza[0-9A-Za-z_\\-]{35}"; "[REDACTED_API_KEY]")
  | gsub("\\beyJ[A-Za-z0-9_-]{8,}\\.[A-Za-z0-9_-]{8,}\\.[A-Za-z0-9_-]{8,}"; "[REDACTED_JWT]")
  | gsub("-----BEGIN [A-Z ]*PRIVATE KEY-----[\\s\\S]*?-----END [A-Z ]*PRIVATE KEY-----"; "[REDACTED_PRIVATE_KEY]")
  | gsub("(?<p>\\b[Bb]earer\\s+)[A-Za-z0-9._~+/=-]{12,}"; "\(.p)[REDACTED_TOKEN]")
  # DSN içindeki kullanıcı:şifre
  | gsub("(?<s>\\b[a-zA-Z][a-zA-Z0-9+.-]*://)[^\\s:/@\"']+:[^\\s@/\"']+@"; "\(.s)[REDACTED]@")
  # anahtar = değer biçimi (API_KEY=..., "password": "...", token: ...)
  | gsub("(?<k>(?i:[A-Za-z0-9_]*(?:api[_-]?key|secret|token|password|passwd|pwd|private[_-]?key|access[_-]?key|app[_-]?key|dsn)[A-Za-z0-9_]*)[\"']?\\s*[:=]\\s*[\"']?)(?<v>[^\\s\"',;}&]{4,})"; "\(.k)[REDACTED]");

def _personal:
  gsub("[A-Za-z0-9._%+-]+@(?!(?:example\\.(?:com|org|net)|anthropic\\.com|github\\.com|users\\.noreply\\.github\\.com)\\b)[A-Za-z0-9-]+(?:\\.[A-Za-z0-9-]+)*\\.[A-Za-z]{2,}"; "[REDACTED_EMAIL]")
  # Türkiye cep telefonu (05xx..., +90 5xx...) ve genel E.164
  | gsub("(?<![\\w+])(?:\\+?90[\\s-]?)?\\(?0?5\\d{2}\\)?[\\s-]?\\d{3}[\\s-]?\\d{2}[\\s-]?\\d{2}(?!\\d)"; "[REDACTED_PHONE]")
  | gsub("(?<![\\w+])\\+[1-9]\\d{9,14}(?!\\d)"; "[REDACTED_PHONE]")
  # T.C. kimlik no (11 hane) ve TR IBAN
  | gsub("(?<![\\w])[1-9]\\d{10}(?!\\d)"; "[REDACTED_ID]")
  | gsub("\\bTR\\d{2}(?:\\s?\\d{4}){5}\\s?\\d{2}\\b"; "[REDACTED_IBAN]")
  # Ev dizini yollarındaki kullanıcı adı
  | gsub("/Users/[^/\\s\"'`]+"; "/Users/[USER]")
  | gsub("/home/[^/\\s\"'`]+"; "/home/[USER]")
  # Ad-soyad alanları
  | gsub("(?<k>\"?(?:first_name|last_name|full_name|firstName|lastName|fullName|ad_soyad|adSoyad)\"?\\s*[:=]\\s*\"?)(?<v>[^\"\\n,}]{1,60})"; "\(.k)[REDACTED_NAME]")
  | gsub("(?<k>(?i:ad[\\s_-]?soyad|isim|full name)\\s*:\\s*)(?<v>[^\\n,;]{2,60})"; "\(.k)[REDACTED_NAME]");

# Yerel mask-terms.txt'teki terimler (kişi adları, başka şirket/proje adları).
def _terms($terms):
  reduce ($terms[]) as $t (.; gsub($t | _esc; "[REDACTED_TERM]"; "i"));

def mask_string($terms): _secrets | _personal | _terms($terms);

def mask($terms): walk(if type == "string" then mask_string($terms) else . end);
