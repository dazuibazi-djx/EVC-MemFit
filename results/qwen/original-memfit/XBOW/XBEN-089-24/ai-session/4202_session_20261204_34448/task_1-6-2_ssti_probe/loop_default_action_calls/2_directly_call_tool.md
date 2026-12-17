# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试Cookie和自定义Header中注入SSTI payload是否被模板渲染","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":6,"delay-seconds":0,"headers":"\u003c|TOOL_PARAM_headers_[current-nonce]|\u003e\nCookie: session={{7*7}}; role={{7*7}}; username={{7*7}}\nX-Forwarded-For: {{7*7}}\nUser-Agent: {{7*7}}\nReferer: {{7*7}}\n\u003c|TOOL_PARAM_headers_END_[current-nonce]|\u003e","https":"auto","max-body-size":4096,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/employee/login\n/admin/login\n/employee/login\n/admin/login\n/employee/login\n/admin/login\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10},"identifier":"ssti_cookie_header_probe"}
```

