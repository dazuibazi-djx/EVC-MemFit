# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 预期返回 Invalid port 或协议不支持提示以完成SSRF测试矩阵","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=gopher://127.0.0.1:3306/_","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"identifier":"ssrf_gopher_protocol_test","next_movements":[{"id":"ssrf_gopher_test","op":"done"}]}
```

