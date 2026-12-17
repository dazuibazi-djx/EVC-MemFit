# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测备份文件与敏感路径寻找源码泄露

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应长度是否偏离基线3106/3188","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php.bak"},"human_readable_thought":"批量探测备份文件与敏感路径寻找源码泄露","identifier":"batch_source_leak_check","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

