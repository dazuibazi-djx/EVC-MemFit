# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 获取/page完整HTML分析输入点和过滤规则

## Params

```json
{"@action":"require_tool","human_readable_thought":"获取/page完整HTML分析输入点和过滤规则","identifier":"get_page_html","next_movements":[{"content":"获取 /page 页面完整HTML响应体","id":"exec_get_page_html","op":"add"},{"content":"向参数注入AAAABBBB标记测试回显","id":"exec_test_marker","op":"add"},{"content":"注入script标签探测过滤边界","id":"exec_test_script","op":"add"}],"server_name":"","tool_require_payload":"do_http_request"}
```

