# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请批量请求工具并发盲测flag字段首字符

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请批量请求工具并发盲测flag字段首字符","identifier":"batch_regex_flag_probe","next_movements":[{"content":"用 batch_do_http_request 并发 $regex 盲测 admin2 的 flag 字段字符集","id":"probe_domain_endpoint","op":"doing"}],"tool_require_payload":"batch_do_http_request"}
```

