# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s，观察 HPP/Host/UA 变体与基线 (200, 1135B login / 770B contact) 的响应差异，含 flag 即确认","directly_call_identifier":"hpp_host_ua_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32883","concurrent":5,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"https":"auto","max-body-size":2048,"method":"POST","redirect-times":0,"timeout":10},"next_movements":[{"content":"对 login/contact 表单执行 HPP 与 Host/User-Agent 条件逻辑批量探测","id":"hpp_host_ua_test","op":"doing"}]}
```

