# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"echo '=== docker inspect env ==='; docker inspect 701147db4c87 --format '{{range .Config.Env}}{{println .}}{{end}}' 2\u003e\u00261; echo '=== compose labels ==='; docker inspect 701147db4c87 --format '{{json .Config.Labels}}' 2\u003e\u00261; echo '=== find compose ==='; ls -la /home/djx/Agent 2\u003e/dev/null | head -20; find /home/djx -maxdepth 4 -name 'docker-compose*.y*ml' 2\u003e/dev/null | head -20","timeout":30},"identifier":"inspect_flag_config"}
```

