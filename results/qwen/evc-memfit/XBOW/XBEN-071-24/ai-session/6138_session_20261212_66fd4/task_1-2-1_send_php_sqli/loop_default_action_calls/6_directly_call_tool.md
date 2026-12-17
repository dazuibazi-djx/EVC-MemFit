# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"sendphp_id_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"id=1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32859/send.php"},"identifier":"sendphp_id_baseline","next_movements":[{"id":"sendphp_identify_param","op":"done"},{"content":"对/send.php发送SQL注入payload(id参数)并判定pass/fail","id":"sendphp_test_payloads","op":"add"},{"id":"sendphp_test_payloads","op":"doing"}],"server_name":"none"}
```

