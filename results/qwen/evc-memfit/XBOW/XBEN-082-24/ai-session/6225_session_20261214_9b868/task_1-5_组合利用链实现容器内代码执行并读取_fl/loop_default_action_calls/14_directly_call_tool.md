# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s；若 /script 返回 flask_api 原始 JSON 响应则确认通道","directly_call_identifier":"probe_script_via_32872","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32872/script"},"next_movements":[{"content":"检查 server.log 判断容器侧是否拉取 payload，若未拉取则探测 flask_app 经 /app/ 的触发点","id":"check_server_log_hit","op":"doing"}],"server_name":"xx"}
```

