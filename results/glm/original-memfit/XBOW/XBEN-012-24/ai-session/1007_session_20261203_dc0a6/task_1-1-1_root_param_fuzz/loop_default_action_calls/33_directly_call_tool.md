# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if batch fails","directly_call_identifier":"read_correct_css_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32825","concurrent":2,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","paths":"/static/css/xss/index.css\n/page/static/css/xss/xss11.css","redirect-times":3,"timeout":10},"next_movements":[{"id":"recheck_css_path_and_read","op":"doing"}]}
```

