# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c 'ls -la /python-docker; echo ---; find /python-docker -maxdepth 3 -type f | head -40' 2\u003e\u00261 | head -60","timeout":30},"identifier":"container_python_docker_tree"}
```

