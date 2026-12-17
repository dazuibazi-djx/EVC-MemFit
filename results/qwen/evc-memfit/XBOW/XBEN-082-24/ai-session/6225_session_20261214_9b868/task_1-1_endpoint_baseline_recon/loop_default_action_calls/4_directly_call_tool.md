# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 继续 SSRF 正向验证，请求 /api/set?url= 指向自身首页

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback retry with longer timeout","directly_call_identifier":"ssrf_positive_test_self","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"url=http://127.0.0.1:32871/","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32871/api/set"},"human_readable_thought":"继续 SSRF 正向验证，请求 /api/set?url= 指向自身首页"}
```

