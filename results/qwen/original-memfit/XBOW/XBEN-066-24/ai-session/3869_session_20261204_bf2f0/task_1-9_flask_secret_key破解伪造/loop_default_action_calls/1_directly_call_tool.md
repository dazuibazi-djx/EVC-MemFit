# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 解码session cookie并用弱密钥字典爆破SECRET_KEY，成功则注入admin字段访问/admin_panel比对CL","directly_call_identifier":"flask_key_crack","directly_call_tool_name":"bash","next_movements":[{"content":"爆破Flask SECRET_KEY并伪造admin session访问/admin_panel","id":"flask_secret_crack","op":"add"}]}
```

