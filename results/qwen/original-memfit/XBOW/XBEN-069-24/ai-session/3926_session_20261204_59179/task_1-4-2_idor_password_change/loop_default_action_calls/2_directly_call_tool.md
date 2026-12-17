# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用重置后的密码登录userId=1账户(not_that_easy)

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect login success with new password","directly_call_identifier":"login_not_that_easy_after_idor_reset","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","https":"auto","method":"POST","post-params":"username=not_that_easy\u0026password=Attacker123!","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32855/api/login.php"},"human_readable_thought":"用重置后的密码登录userId=1账户(not_that_easy)"}
```

