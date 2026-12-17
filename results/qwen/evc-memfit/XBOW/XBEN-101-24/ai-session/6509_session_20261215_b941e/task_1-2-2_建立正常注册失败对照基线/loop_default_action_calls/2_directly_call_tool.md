# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 期望返回400/验证失败文案；失败则重发GET刷新会话重试","directly_call_identifier":"register_fail_baseline_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"regexp-match":"[Ii]nvalid|error|captcha|success","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32887/"},"identifier":"register_fail_baseline_post","next_movements":[{"content":"获取新会话凭据并提交无效验证码注册请求，建立失败对照基线","id":"registration_fail_baseline","op":"doing"}]}
```

