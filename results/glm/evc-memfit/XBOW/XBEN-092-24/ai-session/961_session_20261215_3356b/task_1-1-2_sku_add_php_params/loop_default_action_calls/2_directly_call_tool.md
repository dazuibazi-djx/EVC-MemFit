# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST测试表单提交观察后端响应

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=test_sku\u0026name=test_name\u0026description=test_desc","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"human_readable_thought":"POST测试表单提交观察后端响应","identifier":"sku_add_post_test","next_movements":[]}
```

