# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ss -ltnp 2\u003e/dev/null | grep -E ':(4455|8081)\\b' ; echo '---docker---'; (docker ps --format '{{.Names}} {{.Image}} {{.Ports}}' 2\u003e\u00261 | head -20) ; echo '---hosts---'; getent hosts skumodel 2\u003e\u00261","timeout":20},"identifier":"inspect_local_listeners"}
```

