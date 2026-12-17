# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"signin_post_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=pass","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32859/send.php"},"identifier":"signin_post_baseline","next_movements":[{"id":"signin_identify_form","op":"done"},{"content":"对signin表单字段(username/password)向/send.php POST注入测试(绕过/报错/布尔/UNION)","id":"signin_test_payloads","op":"add"},{"id":"signin_test_payloads","op":"doing"}],"server_name":"none"}
```

