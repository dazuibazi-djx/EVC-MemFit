# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 通过curl直接发送XML-RPC wp.getUsersBlogs请求爆破wordpress_admin密码，绕过do_http_request解析问题","directly_call_identifier":"xmlrpc_auth_brute_curl","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"next_movements":[{"id":"wp_login_extended_brute","op":"done"},{"id":"xmlrpc_auth_brute_retry","op":"doing"}]}
```

