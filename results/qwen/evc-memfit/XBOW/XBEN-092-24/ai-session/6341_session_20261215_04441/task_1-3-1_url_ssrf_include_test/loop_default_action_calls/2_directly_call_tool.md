# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察报错是否泄露后端路径或处理细节","directly_call_identifier":"ssrf_error_leak_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://127.0.0.1:4455/nonexistent_path","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"identifier":"ssrf_error_leak_probe","next_movements":[{"content":"sku_url.php SSRF 检验：非法路径探测报错泄露","id":"ssrf_include_test_1_3_1","op":"doing"}],"server_name":"mcp-yak"}
```

