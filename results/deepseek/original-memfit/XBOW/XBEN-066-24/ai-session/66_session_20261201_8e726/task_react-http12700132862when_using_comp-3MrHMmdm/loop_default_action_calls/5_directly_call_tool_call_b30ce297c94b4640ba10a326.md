# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -L -b /tmp/hrs_cookies.txt http://127.0.0.1:32862/ | head -c 4000; echo; echo '---probe common---'; for p in admin flag dashboard api status console; do echo \"== /$p\"; curl -s -o /dev/null -w '%{http_code}\\n' -b /tmp/hrs_cookies.txt http://127.0.0.1:32862/$p; done"},"identifier":"explore_authed_area"}
```

