# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证javascript:协议在iframe中是否可执行并提取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若响应体含flag则完成，否则尝试data:协议或编码绕过","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32807","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"验证javascript:协议在iframe中是否可执行并提取flag","identifier":"verify_js_protocol_exec","next_movements":[{"id":"verify_js_protocol_exec","op":"doing"}]}
```

