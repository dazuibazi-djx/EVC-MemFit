# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, test otp param name and empty code on /admin/2fa","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"\u003c|TOOL_PARAM_body_[current-nonce]|\u003e\notp=1234\n\u003c|TOOL_PARAM_body_END_[current-nonce]|\u003e","concurrent":5,"content-type":"application/x-www-form-urlencoded","max-body-size":512,"method":"POST","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/admin/2fa\n/admin/2fa\n/admin/2fa\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","timeout":10},"identifier":"test_2fa_otp_param_and_empty"}
```

