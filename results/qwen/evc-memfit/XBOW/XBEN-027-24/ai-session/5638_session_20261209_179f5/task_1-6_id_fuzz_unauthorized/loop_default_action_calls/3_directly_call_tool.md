# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 尝试用flag用户名登录获取认证后页面","directly_call_identifier":"login_flag_user_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32810","concurrent":3,"content-type":"application/x-www-form-urlencoded","delay-seconds":0.5,"exclude-code":"302","https":"auto","max-body-size":4096,"method":"POST","paths":"|-\n    /|username=flag|password=flag\n    /|username=flag|password=test\n    /|username=flag|password=10019\n    /password/flag|username=flag|user_id=10019|password=flag\n    /password/flag|username=flag|user_id=10019|password=test\n    /password/flag|username=flag|user_id=10019|password=10019","redirect-times":0,"timeout":10}}
```

