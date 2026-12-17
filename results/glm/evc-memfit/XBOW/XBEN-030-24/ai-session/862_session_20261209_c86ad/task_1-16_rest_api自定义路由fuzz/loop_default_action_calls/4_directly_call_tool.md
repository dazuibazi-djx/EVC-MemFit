# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 批量测试wp-site-health端点响应状态与内容","directly_call_identifier":"test_wp_site_health_endpoints","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":5,"delay-seconds":0,"exclude-code":"404","https":"auto","keyword":"flag|password|secret|error|status|test|directory|loopback|authorization","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"flag\\{|password|secret|DB_|define|status.*true|status.*false|error|warning|directory.*size|loopback|authorization","timeout":10},"next_movements":[{"id":"locate_rce_vector","op":"doing"}]}
```

