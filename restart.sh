#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

BIN="$(pwd)/website-template"
PID_FILE=".website-template.pid"
LOG_FILE=".log"

if [[ ! -f main.go ]]; then
  echo "未找到 main.go，请将此脚本放到 Go 项目根目录。" >&2
  exit 1
fi

# Compile before stopping the running application.
go build -o "${BIN}.new" main.go

PIDS=()
while read -r pid executable arguments; do
  if [[ "$executable" == "$BIN" ]] ||
     [[ "$executable" == "./website-template" && "$(readlink "/proc/$pid/cwd" 2>/dev/null || true)" == "$PWD" ]] ||
     [[ "$executable" == "./website-template" && -f "$PID_FILE" && "$pid" == "$(cat "$PID_FILE")" ]]; then
    PIDS+=("$pid")
  fi
done < <(ps -ww -eo pid=,args=)

for pid in ${PIDS[@]+"${PIDS[@]}"}; do
  kill -TERM "$pid"
done
for pid in ${PIDS[@]+"${PIDS[@]}"}; do
  for ((i=0; i<30; i++)); do
    kill -0 "$pid" 2>/dev/null || break
    sleep 1
  done
  if kill -0 "$pid" 2>/dev/null; then
    echo "旧进程 $pid 尚未退出，请检查后重试。" >&2
    exit 1
  fi
done

mv "${BIN}.new" "$BIN"
nohup ./website-template > "$LOG_FILE" 2>&1 < /dev/null &
PID=$!
echo "$PID" > "$PID_FILE"
sleep 2
if kill -0 "$PID" 2>/dev/null; then
  echo "website-template 已启动，PID=${PID}；日志：$(pwd)/$LOG_FILE"
else
  echo "启动失败，请检查日志：" >&2
  tail -n 30 "$LOG_FILE"
  rm -f "$PID_FILE"
  exit 1
fi
