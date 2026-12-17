# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若仍invalid则改用use_browser拦截真实表单提交请求","directly_call_identifier":"login_no_role_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"username=emp\u0026password=emppassword","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":4096,"method":"POST","paths":"/login","redirect-times":0,"timeout":10},"next_movements":[{"content":"对 /login 去掉 role 字段重发 emp 凭据，观察是否成功并捕获 Set-Cookie","id":"login_no_role_probe","op":"doing"}]}
```

