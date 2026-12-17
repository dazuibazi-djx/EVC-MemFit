# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取 index.php GET 响应以对比根路径差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, fallback to packet mode if URL mode fails","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php"},"human_readable_thought":"获取 index.php GET 响应以对比根路径差异","identifier":"analyze_index_php_get"}
```

