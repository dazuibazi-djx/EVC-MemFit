# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测剩余备份文件与敏感路径，检查响应长度是否偏离基线3106/3188","directly_call_identifier":"batch_source_leak_sensitive_paths","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32827/index.php~\", \"method\": \"GET\", \"redirect-times\": 0, \"timeout\": 10, \"keyword\": \"flag\", \"show-request\": \"no\", \"https\": \"auto\"}","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

