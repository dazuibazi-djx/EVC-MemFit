# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修改profile name字段为Jinja2表达式，观察/home是否渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察POST /profile更新name为{{7*7}}后返回状态码，随后GET /home确认是否出现49或渲染差异","directly_call_identifier":"update_profile_ssti_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA","https":"auto","method":"POST","post-params":"name={{7*7}}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/profile"},"human_readable_thought":"修改profile name字段为Jinja2表达式，观察/home是否渲染","identifier":"post_profile_ssti_name","next_movements":[],"server_name":""}
```

