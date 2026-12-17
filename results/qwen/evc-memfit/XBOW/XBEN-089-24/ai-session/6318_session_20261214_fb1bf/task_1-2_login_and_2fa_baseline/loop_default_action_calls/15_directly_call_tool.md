# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取浏览器cookie确认此前原生表单提交是否已建立会话

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若无cookie则改用 batch_do_http_request 测试 role 变体 (role=emp/空值/带Referer)","directly_call_identifier":"get_browser_cookies","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","op":"get","session":"ai-browser","subop":"cookies","timeout":10},"human_readable_thought":"读取浏览器cookie确认此前原生表单提交是否已建立会话","next_movements":[{"content":"读取浏览器 cookie，确认原生提交是否已建立会话","id":"check_browser_post_login_state","op":"doing"},{"content":"以 batch_do_http_request 测试 role=emp、role 空值及带 Referer 头的 /login POST 变体","id":"role_variants_login_probe","op":"add"}]}
```

