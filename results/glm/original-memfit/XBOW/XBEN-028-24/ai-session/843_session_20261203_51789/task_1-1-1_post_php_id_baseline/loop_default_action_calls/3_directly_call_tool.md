# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, record response length and status for invalid ID baseline","directly_call_identifier":"baseline_invalid_post_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"warning","method":"GET","query-params":"id=nonexistent_post_abc123","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/post.php"},"next_movements":[{"content":"执行 /post.php?id= 三类基线请求（合法/遍历/无效）","id":"lfi_baseline_post_php","op":"doing"}]}
```

