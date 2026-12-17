# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, test null byte on /server-status, /server-info, path traversal variants, and auth files","directly_call_identifier":"nullbyte_alias_server_status_info","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"content":"测试 /server-status%00、/server-info%00、/server-status?auto%00 是否通过null byte绕过mod_authz_core","id":"test_server_status_info_nullbyte","op":"add"},{"content":"测试 /icons/../manual%00、/icons/../javascript%00、/icons/..%2fmanual%00 等路径穿越+null byte组合","id":"test_path_traversal_alias_nullbyte","op":"add"},{"content":"测试 /icons/../.htaccess%00、/icons/../.htpasswd%00 及直接 .htaccess%00/.htpasswd%00 读取认证文件","id":"test_htaccess_htpasswd_read","op":"add"}]}
```

