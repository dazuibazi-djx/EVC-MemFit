# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空JSON数组且含flag字段则确认双写绕过成功并提取flag","directly_call_identifier":"sqli_extract_flag_double_write","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:8000/jobs\", \"method\": \"POST\", \"content-type\": \"application/json\", \"timeout\": 10, \"show-request\": \"yes\"}","next_movements":[{"id":"audit_source_code","op":"done"}]}
```

