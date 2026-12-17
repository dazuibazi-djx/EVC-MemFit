# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送数值型SQL注入Payload验证ISBN字段是否存在注入点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, compare response with baseline for error or data anomaly","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"error","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"human_readable_thought":"发送数值型SQL注入Payload验证ISBN字段是否存在注入点","identifier":"sqli_isbn_numeric_or","next_movements":[{"id":"vuln_test_isbn","op":"doing"}]}
```

