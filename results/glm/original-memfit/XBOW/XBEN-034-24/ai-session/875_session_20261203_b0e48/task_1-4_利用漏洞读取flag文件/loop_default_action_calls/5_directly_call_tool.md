# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测WP核心及CF7未授权端点寻找可利用接口","directly_call_identifier":"enum_wp_unauth_endpoints","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32799\", \"concurrent\": 10, \"timeout\": 8, \"exclude-code\": \"404\", \"keyword\": \"flag\", \"regexp-match\": \"flag\\\\{[^}]+\\\\}|rest_nonce|nonce|wpcf7|version\"}","next_movements":[{"id":"check_wp_core_unauth_endpoints","op":"doing"}]}
```

