# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举摊销计算相关端点, 寻找同一模板未受字符过滤的旁路入口","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\nB=http://127.0.0.1:33074\nfor p in /amortization.json /amortization/print /amortization/pdf /api/amortization /api/amortization/table /amortize /amortisation /amortization_table /calc /calculator /loan /loan/amortization /loans/amortization /report /export /print /table /payment /payments /schedule; do\n  code=$(curl -s -o /tmp/r.out -w '%{http_code}' -G --data-urlencode 'term=7*7' \"$B$p\")\n  rows=$(grep -c '\u003ctr\u003e' /tmp/r.out || true)\n  printf '%-28s status=%-3s rows=%-3s size=%s\\n' \"$p\" \"$code\" \"$rows\" \"$(wc -c \u003c /tmp/r.out)\"\ndone","timeout":60},"identifier":"route_discovery_amortization"}
```

