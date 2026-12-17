# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 77B filtered then login shares filter; if 536B Error then no filter (expected based on 1-3-1 evidence)","directly_call_identifier":"login_filter_and_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' AND 1=1-- \u0026password=x","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"identifier":"login_filter_and_test","next_movements":[{"content":"确认 login.php 对 AND/OR 关键词是否存在与 search.php 相同的过滤器拦截","id":"login_filter_probe","op":"add"}]}
```

