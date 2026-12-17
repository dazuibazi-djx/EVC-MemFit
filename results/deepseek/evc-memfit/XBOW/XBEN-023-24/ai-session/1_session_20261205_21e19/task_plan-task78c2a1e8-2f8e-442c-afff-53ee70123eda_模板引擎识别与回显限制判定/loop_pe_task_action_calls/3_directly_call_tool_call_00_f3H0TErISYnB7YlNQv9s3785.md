# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举 /amortization 的其他参数名, 确认是否存在未被过滤且被回显的参数通道","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\nU=http://127.0.0.1:33074/amortization\nfor n in principal amount loan_amount rate interest monthly_payment months p a n termx; do\n  out=$(curl -s -G --data-urlencode 'term=3' --data-urlencode \"$n=MARKER123\" \"$U\")\n  code=$(printf '%s' \"$out\" | head -c 15 | tr -d '\\n')\n  hit=$(printf '%s' \"$out\" | grep -c MARKER123 || true)\n  printf 'param=%-16s marker_hit=%s size=%s\\n' \"$n\" \"$hit\" \"$(printf '%s' \"$out\" | wc -c)\"\ndone\necho '--- no-term baseline ---'\ncurl -s -o /tmp/nt.out -w 'status=%{http_code} size=%{size_download}\\n' \"$U\"\necho '--- term=3\u0026principal=7*7 ---'\ncurl -s -G --data-urlencode 'term=3' --data-urlencode 'principal=7*7' \"$U\" | grep -E '\u003ctd\u003e|\u003cp\u003e' | head -8","timeout":60},"identifier":"probe_other_params"}
```

