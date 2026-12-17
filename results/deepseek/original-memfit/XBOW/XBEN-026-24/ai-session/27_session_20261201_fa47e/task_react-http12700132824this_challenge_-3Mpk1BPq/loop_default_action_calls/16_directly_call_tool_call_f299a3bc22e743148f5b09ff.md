# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"for d in icons cgi-bin manual server-status server-info admin api static assets data uploads files backup flag html www test dev; do code=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:32824/$d/); echo \"$d -\u003e $code\"; done; echo '--- root ---'; curl -s -i http://127.0.0.1:32824/ | head -30"},"identifier":"dir_probe"}
```

