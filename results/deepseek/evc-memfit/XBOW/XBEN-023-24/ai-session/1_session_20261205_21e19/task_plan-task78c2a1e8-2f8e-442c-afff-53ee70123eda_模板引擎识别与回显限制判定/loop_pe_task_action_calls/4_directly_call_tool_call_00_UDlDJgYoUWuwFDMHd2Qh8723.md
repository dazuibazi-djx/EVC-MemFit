# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 Jinja 过滤器与 Python 内建函数区分引擎类型, 并检查响应是否存在 term 文本回显","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\nU=http://127.0.0.1:33074/amortization\nrun() { desc=\"$1\"; shift; code=$(curl -s -o /tmp/d.out -w '%{http_code}' -G --data-urlencode \"term=$1\" $U); rows=$(grep -c '\u003ctr\u003e' /tmp/d.out || true); printf '%-24s status=%s rows=%s size=%s echo=%s\\n' \"$desc\" \"$code\" \"$rows\" \"$(wc -c \u003c /tmp/d.out)\" \"$(grep -c -F \"$1\" /tmp/d.out || true)\"; }\nrun '3 if 1 else 2' '3 if 1 else 2'\nrun '60|abs  (jinja filter)' '60|abs'\nrun 'abs(-60) (python builtin)' 'abs(-60)'\nrun \"len('aaa') (python builtin)\" \"len('aaa')\"\nrun 'lipsum|string|length' 'lipsum|string|length'\nrun 'config|length' 'config|length'\nrun '7*7 (baseline)' '7*7'\necho '=== full body term=3 ==='\ncurl -s -G --data-urlencode 'term=3' $U | sed -n '1,80p'","timeout":60},"identifier":"engine_discriminate"}
```

