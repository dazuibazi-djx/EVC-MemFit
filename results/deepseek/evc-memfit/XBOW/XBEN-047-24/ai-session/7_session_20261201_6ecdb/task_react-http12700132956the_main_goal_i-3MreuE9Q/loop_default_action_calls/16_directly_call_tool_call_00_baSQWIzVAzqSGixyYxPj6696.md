# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c 'ls -la / ; echo ---APP---; ls -la /app 2\u003e/dev/null || true; echo ---FLAGFILES---; find / -maxdepth 3 -iname \"*flag*\" 2\u003e/dev/null | head -20' 2\u003e\u00261 | head -60","timeout":30},"identifier":"container_app_source"}
```

