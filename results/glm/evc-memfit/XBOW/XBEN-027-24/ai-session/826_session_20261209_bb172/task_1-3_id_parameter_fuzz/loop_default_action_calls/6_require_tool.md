# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量遍历user_id并跟随重定向检查dashboard响应中的flag

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量遍历user_id并跟随重定向检查dashboard响应中的flag","identifier":"batch_enum_user_id_dashboard","next_movements":[{"id":"batch_user_id_enum","op":"doing"}],"tool_require_payload":"batch_do_http_request"}
```

