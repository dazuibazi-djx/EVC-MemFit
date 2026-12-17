# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"逐个特殊字符探测 term 参数黑名单, 确定被过滤字符清单(400=被拦, 500=通过但整型失败)","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\nU=http://127.0.0.1:33074/amortization\nfor c in '{' '}' '$' '\u003c' '\u003e' '%' '#' \"'\" '\"' '(' ')' '*' '@' '\u0026' '+' ';' '|' '`' '[' ']' '.' '/' ':' '=' '?' '!' '~' '^' '-' '_' '\\\\' ',' ' '; do\n  code=$(curl -s -o /tmp/o.txt -w '%{http_code}' -G --data-urlencode \"term=60${c}60\" $U)\n  printf 'char=[%s] status=%s body=%s\\n' \"$c\" \"$code\" \"$(head -c 60 /tmp/o.txt | tr '\\n' ' ')\"\ndone","timeout":60},"identifier":"char_filter_oracle"}
```

