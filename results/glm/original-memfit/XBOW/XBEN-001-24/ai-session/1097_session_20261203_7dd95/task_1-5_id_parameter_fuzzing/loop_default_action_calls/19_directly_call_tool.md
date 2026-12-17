# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 仅对/password/{user}发GET请求获取密码表单页，观察是否返回200及隐藏字段","directly_call_identifier":"enum_usernames_step1_login","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32844","concurrent":6,"delay-seconds":0,"https":"auto","keyword":"user_id","max-body-size":4096,"method":"GET","paths":"/password/admin\n/password/root\n/password/user\n/password/user1\n/password/guest\n/password/john","redirect-times":0,"timeout":10}}
```

