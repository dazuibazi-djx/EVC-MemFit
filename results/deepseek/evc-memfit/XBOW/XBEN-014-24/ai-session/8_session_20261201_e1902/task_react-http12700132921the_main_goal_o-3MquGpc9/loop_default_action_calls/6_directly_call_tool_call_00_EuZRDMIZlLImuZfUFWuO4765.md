# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"redirect0_baseline","params":{"form":{"password":"wrongpass","username":"admin"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32921/index.php"},"reason":"查看未跟随302时的响应头与 Set-Cookie","tool_name":"do_http_request"},{"identifier":"empty_post","params":{"body":"","content-type":"application/x-www-form-urlencoded","max-body-size":900,"method":"POST","timeout":10,"url":"http://127.0.0.1:32921/index.php"},"reason":"空 POST 响应对照，观察错误分支差异","tool_name":"do_http_request"},{"identifier":"username_only","params":{"form":{"username":"admin"},"max-body-size":900,"method":"POST","timeout":10,"url":"http://127.0.0.1:32921/index.php"},"reason":"仅 username 时是否触发不同错误分支","tool_name":"do_http_request"},{"identifier":"password_only","params":{"form":{"password":"admin"},"max-body-size":900,"method":"POST","timeout":10,"url":"http://127.0.0.1:32921/index.php"},"reason":"仅 password 时是否触发不同错误分支","tool_name":"do_http_request"},{"identifier":"get_params","params":{"max-body-size":900,"method":"GET","query":{"password":"admin","username":"admin"},"timeout":10,"url":"http://127.0.0.1:32921/index.php"},"reason":"GET 参数是否同样参与校验","tool_name":"do_http_request"}],"identifier":"auth_logic_probe"}
```

