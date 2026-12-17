# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"hostname; id; ls -la /app 2\u003e\u00261 | head -30; echo '--- docker ---'; timeout 10 docker ps 2\u003e\u00261 | head -10; echo '--- ports ---'; (ss -ltnp 2\u003e/dev/null || netstat -ltnp 2\u003e/dev/null) | grep -E '32965|8000' | head","timeout":30},"identifier":"check_local_app_dir"}
```

