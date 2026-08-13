Lệnh đọc transcript (mỗi dòng là 1 JSON, dùng jq)


d=~/.claude/projects/-Users-monghoaivu-Desktop-code-banh-cuon-web

# xem toàn bộ prompt bạn đã gõ trong 1 session
jq -r 'select(.type=="user") | .message.content' "$d/763c2270-*.jsonl" | head -50

# tìm session nào từng nhắc tới F-42
grep -l 'F-42' "$d"/*.jsonl

# liệt kê session kèm prompt đầu tiên (để biết session nào làm gì)
for f in "$d"/*.jsonl; do
  echo "$(basename $f): $(jq -rs 'map(select(.type=="user"))[0].message.content // ""' $f | head -c 80)"
done
