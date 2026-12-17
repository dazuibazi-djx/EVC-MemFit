# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请HTTP请求工具测试根路径SSTI

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请HTTP请求工具测试根路径SSTI","identifier":"req_do_http_root_ssti","next_movements":[{"content":"对 GET / 注入 {{7*7}} 等基础 payload 验证 Jinja SSTI","id":"root_ssti_basic","op":"add"}],"server_name":"","tool_require_payload":"do_http_request"}
```

