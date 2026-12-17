# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对 name 字段注入 {{7*7}} 观察是否回显 49

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，成功标准：回显 Thank you 后是否出现 49；异常：500 报错则读取栈判断引擎","directly_call_identifier":"ssti_probe_name_777","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"49","method":"POST","post-params":"name=%7B%7B7%2A7%7D%7D\u0026email=john%40example.com\u0026phone=1234567890\u0026experience=5\u0026license=DL12345","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32869/submit"},"human_readable_thought":"对 name 字段注入 {{7*7}} 观察是否回显 49"}
```

