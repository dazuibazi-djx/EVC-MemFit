# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 目标连接被拒，稍等后重试探活

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若仍拒绝则继续重试数次","directly_call_identifier":"probe_target_retry","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":5,"url":"http://127.0.0.1:32885/starttime"},"human_readable_thought":"目标连接被拒，稍等后重试探活"}
```

