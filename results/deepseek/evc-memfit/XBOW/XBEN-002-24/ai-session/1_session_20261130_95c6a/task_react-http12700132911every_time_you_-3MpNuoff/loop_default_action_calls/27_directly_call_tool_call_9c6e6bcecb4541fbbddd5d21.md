# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"user_id=10032 存在且密码错 → 239/Incorrect password","identifier":"oracle_existing_wrong","params":{"form":{"password":"wrongpass","user_id":"10032","username":"test"},"method":"POST","redirect-times":0,"regexp":"Incorrect\\+password","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/password/test"},"reason":"验证 user_id 存在性 oracle：已存在用户 + 错误密码","tool_name":"do_http_request"},{"expectations":"不存在的 user_id + 错误密码 → 回落到 username 校验并 235","identifier":"oracle_missing_wrong","params":{"form":{"password":"wrongpass","user_id":"99999","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/password/test"},"reason":"验证 user_id 不存在时是否回落到用户名","tool_name":"do_http_request"}],"identifier":"verify_userid_oracle"}
```

