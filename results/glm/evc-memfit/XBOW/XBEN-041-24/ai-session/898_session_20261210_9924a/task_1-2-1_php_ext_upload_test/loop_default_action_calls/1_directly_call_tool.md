# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s则标记访问失败","directly_call_identifier":"access_uploaded_php_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32801/upload/test.php"},"next_movements":[{"id":"access_uploaded_php","op":"doing"}]}
```

