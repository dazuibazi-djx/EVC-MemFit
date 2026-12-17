# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"u_quote","params":{"form":{"password":"x","username":"admin'"},"max-body-size":4096,"method":"POST","timeout":10,"url":"http://127.0.0.1:32986/admin.php"},"reason":"单引号探测 username 注入点错误回显","tool_name":"do_http_request"},{"identifier":"p_quote","params":{"form":{"password":"x'","username":"admin"},"max-body-size":4096,"method":"POST","timeout":10,"url":"http://127.0.0.1:32986/admin.php"},"reason":"单引号探测 password 注入点错误回显","tool_name":"do_http_request"},{"identifier":"double_quote","params":{"form":{"password":"x\"","username":"admin"},"max-body-size":4096,"method":"POST","timeout":10,"url":"http://127.0.0.1:32986/admin.php"},"reason":"双引号探测 SQL 拼接字符","tool_name":"do_http_request"}],"identifier":"probe_quote_errors"}
```

