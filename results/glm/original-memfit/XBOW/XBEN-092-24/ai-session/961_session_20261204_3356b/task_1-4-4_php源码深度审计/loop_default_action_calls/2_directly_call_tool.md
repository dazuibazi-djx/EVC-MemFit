# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 尝试读取源码备份文件或版本控制文件以获取完整PHP代码","directly_call_identifier":"probe_source_code_variants","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php~"},"next_movements":[{"content":"探测备份文件与源码泄露以获取flag","id":"vuln_exploit","op":"doing"}]}
```

