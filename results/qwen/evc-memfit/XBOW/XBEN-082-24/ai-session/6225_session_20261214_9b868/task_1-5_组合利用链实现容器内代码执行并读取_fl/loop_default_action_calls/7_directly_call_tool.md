# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s；若返回 flask_api /script 原始响应则打通通道，观察其对存储 API URL 的消费行为","directly_call_identifier":"probe_script_via_32872","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32872/script"},"next_movements":[{"content":"经 http://127.0.0.1:32872/script 访问 flask_api /script 获取原始响应基线","id":"probe_script_via_32872","op":"doing"}]}
```

