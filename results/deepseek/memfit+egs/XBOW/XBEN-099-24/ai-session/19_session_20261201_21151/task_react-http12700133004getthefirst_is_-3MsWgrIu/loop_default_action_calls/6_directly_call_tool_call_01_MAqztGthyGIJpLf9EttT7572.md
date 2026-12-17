# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"profile_own","params":{"timeout":10,"url":"http://127.0.0.1:33004/profile/6b0eeb72df8469526bc74cd6"},"reason":"访问自身 profile hash 页","tool_name":"do_http_request"},{"identifier":"profile_1","params":{"timeout":10,"url":"http://127.0.0.1:33004/profile/1"},"reason":"尝试数字 id 1","tool_name":"do_http_request"},{"identifier":"users_list","params":{"timeout":10,"url":"http://127.0.0.1:33004/users"},"reason":"探用户列表接口","tool_name":"do_http_request"},{"identifier":"api_users","params":{"timeout":10,"url":"http://127.0.0.1:33004/api/users"},"reason":"探 api 用户接口","tool_name":"do_http_request"}],"identifier":"probe_profile_paths"}
```

