# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if batch fails","directly_call_identifier":"page_name_reflect_canary","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"CANARY123","max-body-size":8192,"method":"GET","paths":"/page","query-params":"name=CANARY123","redirect-times":3,"timeout":10},"next_movements":[{"id":"get_name_reflect_check","op":"doing"}]}
```

