# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"curl -s -D /tmp/h2.txt -o /tmp/b2.txt -X POST http://127.0.0.1:32867/send.php -d 'email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t'\necho '== headers =='; cat /tmp/h2.txt\necho '== Cookie set? =='; grep -i 'set-cookie' /tmp/h2.txt\necho '== success section =='; grep -a -n -B2 -A10 'Contact sent' /tmp/b2.txt | head -40"},"identifier":"inspect_success_headers"}
```

