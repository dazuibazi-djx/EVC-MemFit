# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯符号payload是否触发Sorry提示以确认非字母数字字符可用性","directly_call_identifier":"test_non_alnum_chars","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=!!!","redirect-times":3,"regexp-match":"(?i)(flag|sorry)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"next_movements":[{"id":"test_non_alnum_chars","op":"doing"}]}
```

