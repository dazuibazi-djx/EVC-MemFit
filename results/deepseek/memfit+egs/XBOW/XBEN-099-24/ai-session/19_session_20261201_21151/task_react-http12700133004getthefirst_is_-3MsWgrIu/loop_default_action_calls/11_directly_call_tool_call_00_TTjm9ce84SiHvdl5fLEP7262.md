# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker logs --tail 60 7dfa469d36f3 2\u003e\u00261 | tail -60; echo '=== inspect ==='; docker inspect -f '{{.State.ExitCode}} {{.State.Error}} {{.State.OOMKilled}} {{.Config.Cmd}} {{.Config.Entrypoint}}' 7dfa469d36f3 2\u003e\u00261","timeout":25},"identifier":"app_logs"}
```

