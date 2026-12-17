# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 低频单点探测 /starttime 判断服务是否恢复

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 200则下一轮立即注册 probe7xk2 观察 distance; 仍失败则长间隔等待","directly_call_identifier":"probe_starttime_once","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32885/starttime"},"human_readable_thought":"低频单点探测 /starttime 判断服务是否恢复","identifier":"low_freq_probe_starttime","next_movements":[{"id":"register_when_alive","op":"doing"}]}
```

