# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量探测8个S3路径

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量探测8个S3路径","identifier":"require_batch_http","next_movements":[{"content":"批量GET 8个S3 bucket名路径，判定200/404/403响应","id":"s3_path_bucket_check","op":"add"}],"server_name":"","tool_require_payload":"batch_do_http_request"}
```

