# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 禁用重定向后区分200(用户存在)与302(用户不存在)，之前因redirect-times=3导致所有路径都显示200","directly_call_identifier":"enumerate_usernames_no_redirect","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32797","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","redirect-times":0,"timeout":10}}
```

