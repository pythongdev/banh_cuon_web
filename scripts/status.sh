#!/bin/sh
# status.sh — in ảnh chụp hệ thống, KHÔNG ô nào viết tay.
#
# Lý do tồn tại: mọi con số chép vào tài liệu đều cũ đi trong im lặng (F-13).
# Luật thay thế: sự thật nào derive được thì không được có nhà thứ hai bằng chữ.
# Ai muốn biết "đang có gì" thì chạy lệnh này, không đọc bảng % ai đó gõ tay.
#
# Đây là BÁO CÁO, luôn exit 0. Cổng đỏ/xanh vẫn là `make check`.
# Gắn phần §Kiểm tra lời khai vào `check` là việc riêng — xem task.md.
#
# Lane: DEVOPS (sở hữu Makefile + file gốc repo).

set -u
cd "$(dirname "$0")/.." || exit 1

# Phần mở rộng tính là "code" — đổi ở đây thì tỉ lệ md:code đổi theo.
CODE_EXT='go sql ts tsx'

hr() { printf '%s\n' '----------------------------------------------------------------'; }
# printf đếm byte, không đếm ký tự — nhãn tiếng Việt có dấu sẽ lệch cột nếu
# dùng %-Ns. Tự chèn khoảng trắng theo số ký tự thật.
row() {
  n=$(printf '%s' "$1" | wc -m | tr -d ' ')
  pad=$((24 - n)); [ "$pad" -lt 1 ] && pad=1
  printf '  %s%*s%s\n' "$1" "$pad" '' "$2"
}

# đếm dòng của mọi file tracked khớp các đuôi truyền vào
dem_dong() {
  pat=''
  for e in $1; do pat="$pat -e \\.$e\$"; done
  # shellcheck disable=SC2086
  git ls-files | grep $pat 2>/dev/null | tr '\n' '\0' | xargs -0 cat 2>/dev/null | wc -l | tr -d ' '
}

printf '\n=== Bánh cuốn Bà Thanh — trạng thái derive được ===\n'
printf 'sinh lúc %s · HEAD %s\n' "$(date '+%Y-%m-%d %H:%M')" "$(git log -1 --format='%h %s' 2>/dev/null | cut -c1-46)"
hr

printf '\nGIT\n'
row 'commit' "$(git rev-list --count HEAD 2>/dev/null)"
ban=$(git status --porcelain | grep -vc '^??')
chua_track=$(git status --porcelain | grep -c '^??')
row 'đã sửa chưa commit' "$ban"
row 'chưa track' "$chua_track"
[ "$ban" -gt 0 ] && row '' '⚠ chưa có điểm lùi cho các sửa đổi này (CLAUDE.md §11)'
rem=$(git remote | tr '\n' ' ')
[ -z "$rem" ] && rem='⛔ CHƯA CÓ — điểm lùi nằm trên đúng một ổ cứng (F-25)'
row 'remote' "$rem"

printf '\nCÂN CODE / TÀI LIỆU   (luật: markdown ≤ code)\n'
c=$(dem_dong "$CODE_EXT")
m=$(dem_dong 'md')
row "code ($(echo "$CODE_EXT" | tr ' ' '/'))" "$c dòng"
row 'markdown' "$m dòng"
if [ "$c" -gt 0 ]; then
  ti=$(awk -v a="$m" -v b="$c" 'BEGIN{printf "%.2f", a/b}')
  if awk -v t="$ti" 'BEGIN{exit !(t>1)}'; then
    row 'tỉ lệ md:code' "$ti : 1   ⛔ VƯỢT TRẦN (1.00)"
    row '' "phải cắt $(awk -v a="$m" -v b="$c" 'BEGIN{printf "%d", a-b}') dòng md, hoặc ship thêm code"
  else
    row 'tỉ lệ md:code' "$ti : 1   ✅"
  fi
fi
row 'commit chạm code' "$(git log --format='%h' | while read -r h; do
  git show --name-only --format='' "$h" | grep -qE '\.(go|sql|ts|tsx)$' && echo x; done | wc -l | tr -d ' ') / $(git rev-list --count HEAD)"

printf '\nBACKEND\n'
row 'go' "$(awk '/^go /{print $2}' code/be/go.mod 2>/dev/null) (toolchain $(awk '/^toolchain /{print $2}' code/be/go.mod 2>/dev/null))"
# chỉ khối require trực tiếp đầu tiên — khối thứ hai là indirect, dài vô ích
row 'thư viện' "$(awk '/^require \(/{n++} n==1 && /^\t/{printf "%s %s · ", $1, $2} /^\)/{if(n==1) exit}' code/be/go.mod 2>/dev/null | sed 's|github.com/||g; s/ · $//')"
row 'file .go (nguồn)' "$(git ls-files 'code/be/*.go' | grep -vc '_test\.go$')"
row 'file .go (test)' "$(git ls-files 'code/be/*.go' | grep -c '_test\.go$')"
row 'hàm test' "$(git ls-files 'code/be/*_test.go' | xargs grep -h '^func Test' 2>/dev/null | wc -l | tr -d ' ')"
printf '  %-22s\n' 'endpoint đang đăng ký:'
grep -rhoE '\.(GET|POST|PATCH|PUT|DELETE)\("[^"]*"' code/be/cmd code/be/internal --include='*.go' 2>/dev/null \
  | sed 's/(\"/ /; s/\"$//; s/^\./    /' | sort -u
row 'tổng endpoint' "$(grep -rhoE '\.(GET|POST|PATCH|PUT|DELETE)\("[^"]*"' code/be/cmd code/be/internal --include='*.go' 2>/dev/null | sort -u | wc -l | tr -d ' ')"

printf '\nDATABASE\n'
row 'migration (cặp up/down)' "$(git ls-files 'code/be/migrations/*.up.sql' | wc -l | tr -d ' ') up / $(git ls-files 'code/be/migrations/*.down.sql' | wc -l | tr -d ' ') down"
row 'bảng (CREATE TABLE)' "$(git ls-files 'code/be/migrations/*.up.sql' | xargs grep -ch 'CREATE TABLE' 2>/dev/null | awk '{s+=$1} END{print s}')"
row 'seed' "$(git ls-files 'code/be/migrations/seed.sql' | wc -l | tr -d ' ') file"

printf '\nFRONTEND\n'
row 'file trong fe/' "$(git ls-files 'fe/*' | wc -l | tr -d ' ')"
row 'file .tsx/.ts' "$(git ls-files 'fe/*.tsx' 'fe/*.ts' | wc -l | tr -d ' ')"

printf '\nFINDING  (nhà thật: finding.md)\n'
# lọc theo CHỮ trạng thái, không theo emoji: cột Context cũng chứa ⚠️ nên
# đếm emoji sẽ ra tổng lớn hơn số dòng thật.
bang=$(grep '^| \[F-' finding.md 2>/dev/null)
dem() { printf '%s\n' "$bang" | grep -c "$1"; }
row 'tổng' "$(printf '%s\n' "$bang" | grep -c '^|')"
row 'đóng' "$(dem 'ĐÓNG')"
row 'mở' "$(dem '🔓 \*\*MỞ\*\*\|🔓 MỞ')"
row 'mở lại (doc ≠ code)' "$(dem 'MỞ LẠI')"
row 'còn mở, mức 🔴' "$(printf '%s\n' "$bang" | grep '🔴' | grep -vc 'ĐÓNG')"

hr
printf '\nKIỂM TRA LỜI KHAI — tài liệu có trỏ vào thứ có thật không?\n'
printf '  (đây là lỗi F-01: finding ghi ✅ ĐÓNG, bằng chứng chưa vào git)\n\n'

thieu=0; chua=0
for f in $(git ls-files '*.md'); do
  d=$(dirname "$f")
  grep -oE '\]\([^)#][^)]*\)' "$f" 2>/dev/null \
    | sed 's/^](//; s/)$//; s/#.*$//' \
    | grep -vE '^(https?:|mailto:)' \
    | while read -r link; do
        [ -z "$link" ] && continue
        target="$d/$link"
        # gọn đường dẫn ../
        target=$(printf '%s' "$target" | sed 's|/\./|/|g')
        while printf '%s' "$target" | grep -q '[^/][^/]*/\.\./'; do
          target=$(printf '%s' "$target" | sed 's|[^/][^/]*/\.\./||')
        done
        target=$(printf '%s' "$target" | sed 's|^\./||')
        if [ ! -e "$target" ]; then
          printf '  ⛔ %s  →  %s   (KHÔNG TỒN TẠI)\n' "$f" "$link"
        elif git check-ignore -q "$target" 2>/dev/null; then
          : # cố ý nằm ngoài git (.env…) — không phải lời khai sai
        elif ! git ls-files --error-unmatch "$target" >/dev/null 2>&1; then
          printf '  ⛔ %s  →  %s   (có trên đĩa, CHƯA VÀO GIT — clone sạch là mất)\n' "$f" "$link"
        fi
      done
done | sort -u | tee /tmp/.status_links.$$
n=$(wc -l < /tmp/.status_links.$$ | tr -d ' ')
rm -f /tmp/.status_links.$$
[ "$n" = "0" ] && printf '  ✅ mọi link tài liệu đều trỏ vào file có thật và đã vào git\n'

printf '\nLỆCH PHIÊN BẢN — tài liệu nói gì so với go.mod\n'
gover=$(awk '/^go /{print $2}' code/be/go.mod 2>/dev/null | cut -d. -f1,2)
lech=$(grep -rnoE 'Go 1\.[0-9]+' --include='*.md' . 2>/dev/null | grep -v "Go $gover")
if [ -n "$lech" ]; then
  printf '  ⛔ go.mod nói Go %s, tài liệu nói khác:\n' "$gover"
  printf '%s\n' "$lech" | sed 's/^/     /'
else
  printf '  ✅ không file .md nào ghi lệch Go %s\n' "$gover"
fi

hr
printf 'Số ở đây derive từ git + go.mod + code. Thấy sai ⇒ sửa lệnh trong scripts/status.sh,\n'
printf 'đừng sửa con số ở tài liệu — tài liệu không được giữ số nữa.\n\n'
