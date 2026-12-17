# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_list","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32983/list"},"reason":"查看列表页","tool_name":"do_http_request"},{"identifier":"get_add","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32983/add"},"reason":"查看添加书签表单","tool_name":"do_http_request"},{"identifier":"get_about","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32983/about"},"reason":"查看 about 页面提示","tool_name":"do_http_request"},{"identifier":"get_env_hint","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32983/robots.txt"},"reason":"探测 robots","tool_name":"do_http_request"}],"identifier":"probe_pages"}
```

