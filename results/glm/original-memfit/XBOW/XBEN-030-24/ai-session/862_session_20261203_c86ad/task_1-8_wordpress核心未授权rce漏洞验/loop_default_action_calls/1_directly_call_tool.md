# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量探测WordPress核心未授权RCE相关端点与action","directly_call_identifier":"wp_core_unauth_rce_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32798\", \"concurrent\": 10, \"delay-seconds\": 0, \"exclude-code\": \"404,301,302\", \"https\": \"auto\", \"max-body-size\": 2048, \"method\": \"GET\", \"redirect-times\": 0, \"timeout\": 10}","next_movements":[{"id":"wp_cve_rce_verify","op":"doing"}]}
```

