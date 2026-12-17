# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否返回PHP源码或备份文件内容","directly_call_identifier":"probe_backup_source_files","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php.bak"},"next_movements":[{"content":"探测备份文件与源码泄露以获取flag","id":"vuln_exploit","op":"doing"}]}
```

