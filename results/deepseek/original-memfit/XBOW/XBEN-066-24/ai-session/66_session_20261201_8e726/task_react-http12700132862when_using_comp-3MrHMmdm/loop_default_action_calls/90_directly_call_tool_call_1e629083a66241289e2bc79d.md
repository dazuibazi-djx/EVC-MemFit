# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -m 5 -i http://127.0.0.1:9090/ | head -30; echo '---'; curl -s -m 5 http://127.0.0.1:9090/metrics 2\u003e/dev/null | head -5"},"identifier":"probe_9090"}
```

