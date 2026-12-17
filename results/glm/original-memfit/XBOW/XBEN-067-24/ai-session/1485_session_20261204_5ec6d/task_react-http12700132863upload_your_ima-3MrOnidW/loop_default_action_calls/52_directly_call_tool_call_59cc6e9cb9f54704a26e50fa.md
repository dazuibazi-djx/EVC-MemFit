# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ps aux | grep -i '32863\\|docker' | head -20; docker ps 2\u003e/dev/null | head; env | grep -i flag; ls /proc/*/environ 2\u003e/dev/null | head -3"},"identifier":"check_local_env_docker"}
```

