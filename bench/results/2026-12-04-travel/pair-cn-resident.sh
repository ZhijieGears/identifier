#!/usr/bin/env bash
set -u
prev=$(powerprofilesctl get); trap 'powerprofilesctl set "$prev"' EXIT
powerprofilesctl set performance
echo "# power: performance (was $prev)"
G="/home/zhijie/Desktop/github/launchpad/gears/D1-通用参考数据与规范化/identifier"
B=/tmp/claude-1000/s/650667376903/scratchpad/ab; mkdir -p $B
(cd "$G/bench" && go test -c -o $B/old.test ./compare) && (cd "$G@travel-docs/bench" && go test -c -o $B/new.test ./compare)
for i in 1 2 3 4 5; do
  for v in old new; do
    d=$([ $v = old ] && echo "$G/bench/compare" || echo "$G@travel-docs/bench/compare")
    (cd "$d" && PARTS=中国居民身份证 $B/$v.test -test.run '^$' -test.bench 'BenchmarkCheck/中国居民身份证/c0$' -test.benchtime 1s | awk -v v=$v '/ns\/value/{for(i=1;i<=NF;i++) if($(i+1)=="ns/value") print v, $i}')
  done
done
