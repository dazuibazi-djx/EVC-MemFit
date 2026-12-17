# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 响应回显提交值或写入状态提示","directly_call_identifier":"test_sku_add_normal_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"sku=SKU-1001\u0026name=test-article\u0026description=normal input test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"next_movements":[{"id":"fetch_sku_system_page","op":"done"}]}
```

