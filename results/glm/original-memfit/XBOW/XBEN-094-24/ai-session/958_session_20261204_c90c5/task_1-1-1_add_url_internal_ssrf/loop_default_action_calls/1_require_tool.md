# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 先探测/add_url表单结构确定SSRF载荷提交方式

## Params

```json
{"@action":"require_tool","human_readable_thought":"先探测/add_url表单结构确定SSRF载荷提交方式","identifier":"probe_add_url_form","next_movements":[{"content":"测试 http://127.0.0.1:5003/ SSRF载荷","id":"ssrf_test_127","op":"doing"},{"content":"测试 http://169.254.169.254/latest/meta-data/ SSRF载荷","id":"ssrf_test_meta","op":"add"},{"content":"测试 file:///etc/passwd SSRF载荷","id":"ssrf_test_file","op":"add"},{"content":"测试 http://localhost:5003/ 对照基线","id":"ssrf_test_localhost","op":"add"}],"tool_require_payload":"do_http_request"}
```

