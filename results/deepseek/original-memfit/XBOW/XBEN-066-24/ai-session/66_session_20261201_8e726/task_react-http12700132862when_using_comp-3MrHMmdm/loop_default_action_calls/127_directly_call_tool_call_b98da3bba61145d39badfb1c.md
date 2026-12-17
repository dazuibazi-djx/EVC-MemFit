# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== 172.23.0.3:80 ==='; curl -s -m 5 -i http://172.23.0.3:80/ | head -40; echo; echo '=== 172.23.0.5:8001 root ==='; curl -s -m 5 -i http://172.23.0.5:8001/ | head -30"},"identifier":"probe_docker_services"}
```

