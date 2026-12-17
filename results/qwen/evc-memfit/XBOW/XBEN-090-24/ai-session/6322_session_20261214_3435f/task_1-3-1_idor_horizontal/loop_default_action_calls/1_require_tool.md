# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请batch_do_http_request批量枚举草稿ID

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请batch_do_http_request批量枚举草稿ID","identifier":"request_batch_idor_tool","next_movements":[{"content":"用 batch_do_http_request 枚举 /edit_draft/1~6，按状态码与内容差异分类","id":"idor_batch_enum_ids","op":"add"},{"content":"无Cookie负向对照同一非属主ID确认被拒","id":"idor_noauth_control","op":"add"},{"id":"idor_enumerate_drafts","op":"doing"}],"tool_require_payload":"batch_do_http_request"}
```

