# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证'in'运算符对namespace.keys()是否安全以区分500来源

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 302表示in运算符安全，500表示in本身被拦截","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32789/profile\", \"method\": \"POST\", \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ\", \"post-params\": \"name={% if 'request' in namespace.keys() %}{{1}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"验证'in'运算符对namespace.keys()是否安全以区分500来源","identifier":"test_namespace_in_operator_safe","next_movements":[{"id":"try_namespace_or_filters","op":"doing"}]}
```

