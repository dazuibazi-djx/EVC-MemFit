# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 密码爆破无效，改为Fuzz user_id尝试绕过密码校验

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 通过响应非302或长度非239识别绕过成功","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":10,"delay-seconds":0,"exclude-size":"239","https":"auto","max-body-size":4096,"method":"POST","redirect-times":0,"timeout":10},"human_readable_thought":"密码爆破无效，改为Fuzz user_id尝试绕过密码校验","identifier":"idor_bypass_user_id_fuzz","next_movements":[{"id":"correct_password_brute","op":"doing"}]}
```

