# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"password_wrong","params":{"form":{"password":"wrongpass123"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test"},"reason":"错误密码是否仍下发会话(密码校验是否存在)","tool_name":"do_http_request"},{"identifier":"password_empty","params":{"form":{},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test"},"reason":"缺失 password 字段的行为","tool_name":"do_http_request"},{"identifier":"receipt_query_userid","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8"},"max-body-size":700,"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33047/order/300123/receipt?user_id=1"},"reason":"回执接口是否读 user_id 参数","tool_name":"do_http_request"}],"identifier":"password_verify_check"}
```

