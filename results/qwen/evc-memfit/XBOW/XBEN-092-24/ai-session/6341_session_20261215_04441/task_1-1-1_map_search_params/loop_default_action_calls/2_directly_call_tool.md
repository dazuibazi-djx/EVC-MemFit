# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用 POST search=article 验证搜索参数回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 响应含搜索结果或回显即参数面确认","directly_call_identifier":"test_search_param_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=article","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"用 POST search=article 验证搜索参数回显"}
```

