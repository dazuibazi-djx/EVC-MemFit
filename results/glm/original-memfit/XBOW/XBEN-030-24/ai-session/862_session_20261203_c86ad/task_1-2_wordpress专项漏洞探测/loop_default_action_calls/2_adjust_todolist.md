# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: brute工具不支持Web表单，修正TODO为HTTP POST爆破并标记xmlrpc探测进行中

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"brute工具不支持Web表单，修正TODO为HTTP POST爆破并标记xmlrpc探测进行中","identifier":"fix_wp_brute_force_todo","next_movements":[{"id":"wp_brute_force","op":"delete"},{"content":"使用do_http_request对wp-login.php进行HTTP POST弱口令爆破","id":"wp_login_http_brute","op":"add"},{"id":"wp_xmlrpc_probe","op":"doing"}]}
```

