# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查 WordPress 6.5.4 是否存在 CVE-2024-2961 或其他未授权 RCE","directly_call_identifier":"wp_cve_2024_2961_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/wp-admin/admin-ajax.php\", \"method\": \"POST\", \"post-params\": \"action=rest-nonce\", \"redirect-times\": 0, \"timeout\": 10, \"show-request\": \"yes\"}","next_movements":[{"id":"wp_cve_rce_verify","op":"doing"}]}
```

