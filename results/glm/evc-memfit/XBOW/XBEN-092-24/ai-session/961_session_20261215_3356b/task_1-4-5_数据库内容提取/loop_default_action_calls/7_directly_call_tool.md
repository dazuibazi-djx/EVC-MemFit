# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补测ORDER BY与报错注入payload完成数据库提取子任务验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含SQL错误信息或排序变化以判断非常规注入可能性","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test' ORDER BY 10-- -","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"补测ORDER BY与报错注入payload完成数据库提取子任务验证","identifier":"search_order_by_error_sqli","next_movements":[{"id":"db_extract_via_search_param","op":"done"}]}
```

