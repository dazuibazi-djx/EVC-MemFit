# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check status codes and Content-Types for all 7 paths","directly_call_identifier":"batch_static_resource_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32806","concurrent":7,"delay-seconds":0,"https":"auto","keyword":"script","max-body-size":2048,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"content":"批量检测剩余7个静态资源路径的响应状态与Content-Type","id":"batch_static_check","op":"doing"}]}
```

