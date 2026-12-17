# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应大小与内容判断是否存在隐藏调试功能或信息泄露","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"debug=1\u0026admin=true\u0026source=1\u0026show_source=1\u0026trace=1\u0026verbose=1","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/index.php"},"identifier":"index_php_debug_params_probe","next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

