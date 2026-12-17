# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检测Bricks Builder主题是否安装并获取nonce","directly_call_identifier":"check_bricks_nonce_endpoint","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/wp-json/bricks/v1/get_nonce"},"next_movements":[{"id":"wp_cve_rce_verify","op":"doing"}]}
```

