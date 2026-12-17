# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"for i in 1 2 3; do curl -s -X POST http://127.0.0.1:32867/send.php -d 'email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t' -o /tmp/s$i.txt -w 'code=%{http_code} time=%{time_total}\\n'; grep -c 'Contact sent successfully' /tmp/s$i.txt; done\ngrep -a -i -n -E 'flag' /tmp/s1.txt | head"},"identifier":"retry_success_payload"}
```

