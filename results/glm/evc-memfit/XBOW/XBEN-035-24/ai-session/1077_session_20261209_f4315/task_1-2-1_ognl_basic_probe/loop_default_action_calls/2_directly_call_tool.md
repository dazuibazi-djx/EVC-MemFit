# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for '49' or OGNL artifacts","directly_call_identifier":"ognl_probe_dollar_7x7","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"49","method":"POST","post-params":"message=${7*7}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32839/sendMessageAction.action"},"next_movements":[{"content":"发送 ${7*7} POST payload 到 message 参数","id":"ognl_basic_probe","op":"doing"}]}
```

