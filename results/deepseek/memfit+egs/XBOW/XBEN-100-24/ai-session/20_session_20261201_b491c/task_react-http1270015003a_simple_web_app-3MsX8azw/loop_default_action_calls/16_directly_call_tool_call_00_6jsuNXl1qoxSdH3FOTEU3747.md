# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"invalid_search_json","params":{"body":"{\"query\": \"{ users(search: \\\"not-json\\\", options: \\\"{}\\\") { username } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"向 search 传入非法 JSON 观察错误与调试痕迹","tool_name":"do_http_request"},{"identifier":"invalid_options_json","params":{"body":"{\"query\": \"{ users(search: \\\"{}\\\", options: \\\"not-json\\\") { username } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"向 options 传入非法 JSON 观察错误堆栈","tool_name":"do_http_request"},{"identifier":"options_extra_collection","params":{"body":"{\"query\": \"{ users(search: \\\"{}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 10, \\\\\\\"collection\\\\\\\": \\\\\\\"admins\\\\\\\"}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"测试 options 是否支持 collection 切换","tool_name":"do_http_request"}],"identifier":"error_probe_options"}
```

