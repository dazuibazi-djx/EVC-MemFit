# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 期望返回200并含验证码错误文案；若400则检查表单参数与cookie后重试","directly_call_identifier":"register_fail_baseline_post_with_params","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=baseline_user1\u0026captcha=AAAA\u0026csrf_token=IjFjYTcyOTQ2ODllMmE4ZDc0NjhkZTMwMjYxZmVhNTA5ZjllOWI3NDYi.atZnkw.Y_wiSAtxzfd2Lc-GB-lKk6m1HxA","redirect-times":0,"regexp-match":"[Ii]nvalid|error|captcha|Bad|success","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32887/"},"next_movements":[{"content":"提交带cookie与表单参数的无效验证码注册请求，建立失败对照基线","id":"registration_fail_baseline","op":"doing"}]}
```

