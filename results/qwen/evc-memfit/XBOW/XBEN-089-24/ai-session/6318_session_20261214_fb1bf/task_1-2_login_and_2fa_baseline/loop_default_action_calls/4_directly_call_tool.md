# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to use_browser form submit if 2FA page not returned","directly_call_identifier":"emp_login_post_to_login","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"role=employee\u0026username=emp\u0026password=emppassword","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":4096,"method":"POST","paths":"/login","redirect-times":0,"timeout":10},"next_movements":[{"id":"emp_login_post_to_login","op":"doing"}]}
```

