# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 服务恢复则继续测 /profile/\u003c候选ID\u003e，仍拒绝则留档重试","directly_call_identifier":"probe_target_alive","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32885/"},"identifier":"probe_target_alive","next_movements":[{"content":"探活目标服务，恢复后无凭据 GET /profile/\u003c候选ID\u003e 验证 URL 标识越权","id":"probe_alive","op":"add"}],"server_name":""}
```

