# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试search参数LIKE通配符与ORDER BY探测非常规SQLi

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应体大小或内容是否因通配符/排序变化，判断是否存在隐式SQL拼接","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=%25","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"测试search参数LIKE通配符与ORDER BY探测非常规SQLi","identifier":"search_like_wildcard_enum"}
```

