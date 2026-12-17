# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对比实体编码Payload与基线响应差异，确认服务端处理逻辑及flag位置

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 分析响应体结构差异定位flag或执行反馈","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|Let the game begin|alert|XSS|onerror|onload)","timeout":10},"human_readable_thought":"对比实体编码Payload与基线响应差异，确认服务端处理逻辑及flag位置","identifier":"entity_payload_response_diff_analysis","next_movements":[{"id":"entity_payload_response_diff","op":"doing"}]}
```

