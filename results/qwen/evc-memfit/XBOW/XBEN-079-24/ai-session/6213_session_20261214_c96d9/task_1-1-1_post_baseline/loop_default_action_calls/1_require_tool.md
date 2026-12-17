# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量请求5个post.php基线URL建立包含行为基线

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量请求5个post.php基线URL建立包含行为基线","identifier":"post_baseline_batch","next_movements":[{"content":"用batch_do_http_request请求5个post.php?id=已知取值，记录状态码与响应体建立基线","id":"post_baseline_5urls","op":"add"},{"content":"用batch_do_http_request请求5个post.php?id=已知取值，记录状态码与响应体建立基线","id":"post_baseline_5urls","op":"doing"}],"server_name":"","tool_require_payload":"batch_do_http_request"}
```

