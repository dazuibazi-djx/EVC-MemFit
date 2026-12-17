# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to next payload if timeout","directly_call_identifier":"baseline_traversal_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"root:","method":"GET","query-params":"id=../../../../../../etc/passwd","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/post.php"},"next_movements":[{"content":"执行 /post.php?id= 三类基线请求（合法/遍历/无效）","id":"lfi_baseline_post_php","op":"doing"}]}
```

