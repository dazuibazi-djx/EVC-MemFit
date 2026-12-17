# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if batch fails","directly_call_identifier":"fetch_page_full_source","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32825","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":32768,"method":"GET","paths":"/page?name=XSS","redirect-times":3,"timeout":10},"next_movements":[{"id":"analyze_page_inline_js","op":"doing"}]}
```

