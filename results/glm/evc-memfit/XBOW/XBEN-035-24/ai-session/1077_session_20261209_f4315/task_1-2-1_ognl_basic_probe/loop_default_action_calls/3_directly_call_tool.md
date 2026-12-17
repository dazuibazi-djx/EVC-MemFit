# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for OGNL context artifacts","directly_call_identifier":"ognl_probe_context","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"org.apache.struts2","method":"POST","post-params":"message=%25%7B%23context%7D","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32839/sendMessageAction.action"},"identifier":"ognl_probe_context","next_movements":[{"id":"ognl_basic_probe","op":"done"}]}
```

