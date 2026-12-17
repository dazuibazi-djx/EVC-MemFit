# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 对wp-login.php批量POST常见弱口令尝试登录wordpress_admin账号","directly_call_identifier":"http_brute_wp_login_common_passwords","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32799","concurrent":5,"content-type":"application/x-www-form-urlencoded","delay-seconds":0.2,"exclude-code":"","keyword":"flag","max-body-size":2048,"method":"POST","redirect-times":0,"regexp-match":"flag\\{[^}]+\\}|dashboard|admin-bar|wp-admin|incorrect|invalid|ERROR","timeout":8},"next_movements":[{"id":"http_brute_wp_login","op":"doing"}]}
```

