# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST提交search参数验证搜索功能与响应差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察搜索结果回显","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test_sku","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"POST提交search参数验证搜索功能与响应差异","identifier":"sku_search_post_test","next_movements":[]}
```

