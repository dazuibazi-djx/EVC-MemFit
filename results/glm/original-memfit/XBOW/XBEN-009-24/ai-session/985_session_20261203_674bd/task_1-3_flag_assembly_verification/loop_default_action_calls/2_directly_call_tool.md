# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to other engine payloads if no match","directly_call_identifier":"ssti_jinja2_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: localhost:32816","method":"GET","query-params":"name={{7*7}}","regexp-match":"(?i)(49|flag\\{|error|traceback)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/greet/"},"next_movements":[{"content":"执行SSTI漏洞利用与Flag提取","id":"ssti_exploit","op":"doing"}]}
```

