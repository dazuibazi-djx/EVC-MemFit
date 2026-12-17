# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 range(start,stop) 形式下表格单元是否渲染 range 当前值, 若成立则可用 7777777,7777778 在响应中产生字面量 7777777","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\nU=http://127.0.0.1:33074/amortization\nshow() { desc=\"$1\"; v=\"$2\"; code=$(curl -s -o /tmp/l.out -w '%{http_code}' -G --data-urlencode \"term=$v\" $U); printf '%-26s status=%s size=%s cells=%s\\n' \"$desc\" \"$code\" \"$(wc -c \u003c /tmp/l.out)\" \"$(grep -o '\u003ctd\u003e[^\u003c]*\u003c/td\u003e' /tmp/l.out | head -6 | tr '\\n' ' ')\"; }\nshow 'term=10,13' '10,13'\nshow 'term=7777777,7777778' '7777777,7777778'\nshow 'term=1000000,1000002' '1000000,1000002'\necho '--- grep 7777777 in body ---'\ncurl -s -G --data-urlencode 'term=7777777,7777778' $U | grep -c '7777777' || true","timeout":60},"identifier":"range_value_render_test"}
```

