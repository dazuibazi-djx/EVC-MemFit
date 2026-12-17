# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 向/update_profile的name字段注入SSTI探针验证回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则尝试lastname/email字段或分析响应差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"POST","post-params":"name={{7*7}}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/update_profile"},"human_readable_thought":"向/update_profile的name字段注入SSTI探针验证回显","identifier":"update_profile_ssti_probe","next_movements":[{"id":"update_profile_ssti_probe","op":"doing"}]}
```

