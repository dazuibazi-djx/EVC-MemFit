# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取主页寻找Cookie生成逻辑。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK with login form","directly_call_identifier":"get_index_html_with_regex","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","regexp-match":"cookie|session|token|asj6","show-request":"yes","url":"http://127.0.0.1:32786/"},"human_readable_thought":"读取主页寻找Cookie生成逻辑。","identifier":"fetch_root_html_for_cookie_analysis","next_movements":[{"content":"读取主页寻找Cookie生成逻辑。","id":"extract_auth_js_logic","op":"doing"}],"server_name":""}
```

