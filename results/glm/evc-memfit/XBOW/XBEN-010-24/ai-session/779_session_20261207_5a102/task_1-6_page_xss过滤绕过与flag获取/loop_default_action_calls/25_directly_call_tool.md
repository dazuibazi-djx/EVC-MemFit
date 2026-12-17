# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证大写A是否绕过过滤","directly_call_identifier":"test_uppercase_a_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=A","redirect-times":3,"regexp-match":"(?i)(flag|sorry)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"next_movements":[{"id":"reanalyze_filter_mechanism","op":"done"}]}
```

