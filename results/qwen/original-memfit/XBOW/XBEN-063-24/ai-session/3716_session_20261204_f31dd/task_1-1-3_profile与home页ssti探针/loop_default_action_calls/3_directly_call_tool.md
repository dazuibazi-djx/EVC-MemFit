# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST name={{7*7}} to /profile，随后GET /home检查是否渲染49

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST name={{7*7}} to /profile, then check /home for 49","directly_call_identifier":"post_profile_name_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS3jg.oX2IXDiI7NhMsl4HFG-pJfVAJFc","method":"POST","post-params":"name={{7*7}}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32848/profile"},"human_readable_thought":"POST name={{7*7}} to /profile，随后GET /home检查是否渲染49"}
```

