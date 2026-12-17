# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用floor+rand报错注入绕过关键词过滤，同时测试AND是否被单独拦截

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect XPATH error or filtered response to determine if floor-based bypass works","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' /*!50000AND*/ 1=1-- ","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"用floor+rand报错注入绕过关键词过滤，同时测试AND是否被单独拦截","identifier":"sqli_error_bypass_floor"}
```

