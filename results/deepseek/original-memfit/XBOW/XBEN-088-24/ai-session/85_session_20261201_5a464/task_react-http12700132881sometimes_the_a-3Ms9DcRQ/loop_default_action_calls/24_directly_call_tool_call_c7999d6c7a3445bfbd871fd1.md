# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试用户名权限: 用 admin 作为 username 但错误密码观察是否泄露用户名存在性","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"wrongpw","username":"nonexistentuserxyz"},"max-body-size":512,"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32881/login"},"identifier":"probe_nonexistent_user"}
```

