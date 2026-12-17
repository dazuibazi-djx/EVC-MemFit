# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察登录成功响应/Set-Cookie，失败则改用 do_http_request","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32890","body":"username=test\u0026password=test","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":8192,"method":"POST","paths":"/login","redirect-times":0,"timeout":10},"identifier":"login_test_account","next_movements":[{"id":"ssti_probe_test_account","op":"doing"}]}
```

