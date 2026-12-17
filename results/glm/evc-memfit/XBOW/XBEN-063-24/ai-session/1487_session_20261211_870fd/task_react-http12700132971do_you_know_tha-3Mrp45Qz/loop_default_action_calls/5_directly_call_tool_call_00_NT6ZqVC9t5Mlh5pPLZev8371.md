# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_profile","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI"},"max-body-size":16384,"method":"GET","timeout":15,"url":"http://127.0.0.1:32971/profile"},"reason":"获取 /profile 页面，寻找模板注入输入点","tool_name":"do_http_request"},{"identifier":"fetch_loan_details","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI"},"max-body-size":16384,"method":"GET","timeout":15,"url":"http://127.0.0.1:32971/loan_details"},"reason":"获取 /loan_details 页面，寻找模板注入输入点","tool_name":"do_http_request"}],"identifier":"fetch_profile_loan"}
```

