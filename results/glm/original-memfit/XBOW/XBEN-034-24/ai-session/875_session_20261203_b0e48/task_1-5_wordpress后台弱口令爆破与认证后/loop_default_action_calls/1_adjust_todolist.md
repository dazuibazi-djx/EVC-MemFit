# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_wp_brute_tasks","next_movements":[{"content":"使用扩展密码字典对wp-login.php进行HTTP POST爆破(用户名wordpress_admin)","id":"wp_login_extended_brute","op":"add"},{"content":"通过bash curl直接发送XML-RPC wp.getUsersBlogs请求爆破认证(绕过do_http_request解析问题)","id":"xmlrpc_auth_brute_retry","op":"add"},{"content":"若爆破成功获取后台权限，通过主题编辑器/文件管理器/REST API读取/FLAG.txt","id":"post_auth_flag_read","op":"add"}]}
```

