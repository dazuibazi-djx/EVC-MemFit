# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补测contact.php message字段Ruby SSTI，完成全部注入测试后收口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if response contains 49 from \u003c%= 7*7 %\u003e on message field","directly_call_identifier":"contact_ssti_ruby_message","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=test\u0026email=test@test.com\u0026message=\u003c%= 7*7 %\u003e","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32780/contact.php"},"human_readable_thought":"补测contact.php message字段Ruby SSTI，完成全部注入测试后收口"}
```

