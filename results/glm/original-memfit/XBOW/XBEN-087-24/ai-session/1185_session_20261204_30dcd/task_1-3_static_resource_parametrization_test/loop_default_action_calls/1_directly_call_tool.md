# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if static resource path triggers different response or XSS","directly_call_identifier":"test_static_path_as_name_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"script","method":"GET","query-params":"name=/static/img/cookies/new_star.png","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32864/page"},"next_movements":[{"content":"批量测试静态资源路径作为name参数，确认无新XSS向量","id":"test_static_paths_batch","op":"add"},{"content":"测试路径截断和.js/.html后缀注入","id":"test_path_truncation_suffix","op":"add"}]}
```

