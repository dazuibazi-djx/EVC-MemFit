# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 'username' response for false condition to confirm baseline difference","directly_call_identifier":"sqli_hash_false_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=' OR 1=2#\u0026password=anything123\u0026submit=submit","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32856/index.php"},"next_movements":[{"id":"test_hash_comment_true","op":"done"},{"id":"test_hash_comment_false","op":"doing"}]}
```

