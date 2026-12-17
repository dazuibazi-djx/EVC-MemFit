# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step3 with is_premium to complete registration with old working session, check if post-registration page renders name/email through template","directly_call_identifier":"post_step3_complete_reg_old_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: sessionid=hs1symk6ecvkeex30opaaydkgw5dp2i7; csrftoken=ubwdLV9X7DTbgFtN88JEXD7PQ10ncb8F\nReferer: http://127.0.0.1:32795/accounts/register/step3/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=DFhy6m3ghTdfumYafFdZa0xCNE5Yh1w8XGDBH723emWgARhNdDMtXtuhtvVbj2uD\u0026is_premium=on","redirect-times":1,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step3/"}}
```

