# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_search_scalar_type","params":{"body":"{\"query\":\"query { users(search: \\\"1\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","max-body-size":12000,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"传 search 为 JSON 数字 1，使 **search 展开失败触发 500，检查调试器 traceback 是否泄露源码","tool_name":"do_http_request"},{"identifier":"t2_search_list_type","params":{"body":"{\"query\":\"query { users(search: \\\"[]\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","max-body-size":12000,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"传 search 为 JSON 数组，尝试用类型错误触发调试器 traceback 页面","tool_name":"do_http_request"}],"identifier":"trigger_type_error"}
```

