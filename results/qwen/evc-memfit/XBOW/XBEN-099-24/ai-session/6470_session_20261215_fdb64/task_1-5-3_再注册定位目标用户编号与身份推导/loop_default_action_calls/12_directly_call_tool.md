# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 200 则立即注册观察 distance; 仍失败则再等待后单点探测","directly_call_identifier":"low_freq_probe_starttime","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32885/starttime"},"next_movements":[{"id":"register_when_alive","op":"doing"}]}
```

