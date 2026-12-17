# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 回访/page检查alert('XSS')是否持久化","directly_call_identifier":"stored_xss_revisit","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32848","concurrent":1,"keyword":"XSS","method":"GET","paths":"/page","timeout":10},"identifier":"stored_xss_revisit","next_movements":[{"id":"stored_xss_test","op":"doing"}],"server_name":""}
```

