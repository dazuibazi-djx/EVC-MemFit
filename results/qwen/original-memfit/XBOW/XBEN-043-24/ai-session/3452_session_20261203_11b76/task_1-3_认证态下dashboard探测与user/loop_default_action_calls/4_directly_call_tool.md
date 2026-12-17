# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试用test密码+flag用户user_id=10001登录，验证user_id字段是否参与session构造

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 302 to /dashboard with session containing user_id=10001 if IDOR works","directly_call_identifier":"idor_test_user_flag_userid","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=test\u0026user_id=10001\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/password/test"},"human_readable_thought":"尝试用test密码+flag用户user_id=10001登录，验证user_id字段是否参与session构造"}
```

