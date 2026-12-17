# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: GET请求获取页面源码与响应头

## Params

```json
{"@action":"require_tool","human_readable_thought":"GET请求获取页面源码与响应头","identifier":"get_index_php_source","next_movements":[{"content":"对 /index.php 发送 GET 请求获取响应体与响应头","id":"fetch_index_source","op":"add","op_done_check":false}],"tool_require_payload":"do_http_request"}
```

