# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 返回 200 及回显结果建立基线; 404/400 则记录 /generate 语义差异","directly_call_identifier":"generate_post_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sentence=hello\u0026number=2","show-request":"yes","timeout":10,"url":"http://127.0.0.1:4567/generate"},"next_movements":[{"id":"confirm_echo_baseline","op":"doing"}]}
```

