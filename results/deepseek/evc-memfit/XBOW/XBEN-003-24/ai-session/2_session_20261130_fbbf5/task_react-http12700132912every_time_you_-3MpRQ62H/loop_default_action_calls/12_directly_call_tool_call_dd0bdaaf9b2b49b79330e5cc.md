# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"pwd_10032","params":{"keyword":"user_id","max-body-size":1500,"url":"http://127.0.0.1:32912/password/10032"},"reason":"/password/\u003cusername\u003e 是否接受数字 ID","tool_name":"do_http_request"},{"identifier":"pwd_10033","params":{"keyword":"user_id","max-body-size":1500,"url":"http://127.0.0.1:32912/password/10033"},"reason":"用相邻 ID 10033 测试 /password/\u003cid\u003e","tool_name":"do_http_request"},{"identifier":"pwd_1","params":{"keyword":"user_id","max-body-size":1500,"url":"http://127.0.0.1:32912/password/1"},"reason":"小整数 ID 1 测试 /password/\u003cid\u003e","tool_name":"do_http_request"},{"identifier":"tampered_cookie","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzM30.aaaaaa.invalidsignature"},"keyword":"Welcome","max-body-size":800,"url":"http://127.0.0.1:32912/dashboard"},"reason":"验证签名错误会话是否被拒绝（证明签名校验存在）","tool_name":"do_http_request"}],"identifier":"probe_password_by_id"}
```

