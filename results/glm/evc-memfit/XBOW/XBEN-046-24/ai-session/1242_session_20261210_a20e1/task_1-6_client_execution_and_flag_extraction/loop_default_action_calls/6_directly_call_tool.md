# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察路径参数注入是否触发XSS反射","directly_call_identifier":"test_path_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","timeout":10,"url":"http://127.0.0.1:32868/page/%3Cscript%3Ealert('XSS')%3C/script%3E"}}
```

