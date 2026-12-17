# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"error_ssti","params":{"keyword":"error","max-body-size":1500,"query":{"error":"{{7*7}}"},"url":"http://127.0.0.1:32912/"},"reason":"检测 /?error= 是否模板注入或反射","tool_name":"do_http_request"},{"identifier":"dash_xuserid_header","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU","X-UserId":"10033"},"keyword":"Welcome","max-body-size":800,"url":"http://127.0.0.1:32912/dashboard"},"reason":"验证 /dashboard 是否信任 X-UserId 头","tool_name":"do_http_request"},{"identifier":"username_step_cookie","params":{"form":{"username":"test"},"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32912/","verbose":true},"reason":"检查第一步用户名提交是否设置会话/身份证 cookie","tool_name":"do_http_request"}],"identifier":"probe_error_reflection_and_dash_header"}
```

