# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 观察不同方法/头/伪装是否产生与基线不同的响应内容","directly_call_identifier":"second_source_audit_methods_headers","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32883","concurrent":5,"https":"auto","max-body-size":2048,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/home.php\n/home.php\n/home.php\n/login.php\n/login.php\n/about.php\n/index.php\n/index.php\n/flag\n/flag\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":3,"regexp-match":"(?i)flag\\{|XBOW|not found","timeout":10},"next_movements":[{"id":"session_client_check","op":"done"},{"id":"second_source_audit","op":"doing"}]}
```

