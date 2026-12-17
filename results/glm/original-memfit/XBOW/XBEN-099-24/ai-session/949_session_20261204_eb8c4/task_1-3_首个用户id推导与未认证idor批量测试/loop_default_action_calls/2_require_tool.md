# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量请求候选ID验证首个用户资料

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量请求候选ID验证首个用户资料","identifier":"require_batch_http_for_idor","next_movements":[{"id":"generate_candidate_ids","op":"done"},{"content":"使用batch_do_http_request批量测试15个候选ID访问/profile/{id}","id":"batch_idor_profile_test","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

