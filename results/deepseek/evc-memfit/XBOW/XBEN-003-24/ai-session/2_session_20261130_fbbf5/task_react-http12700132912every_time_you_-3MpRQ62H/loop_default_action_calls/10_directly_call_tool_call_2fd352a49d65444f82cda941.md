# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dash_query_uid","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw17Dg.CNUQCgUSor5c5nPa9tCT6lt7j5M"},"keyword":"Welcome","max-body-size":2048,"query":{"user_id":"10033"},"url":"http://127.0.0.1:32912/dashboard"},"reason":"验证 /dashboard 是否接受 user_id 查询参数控制展示身份","tool_name":"do_http_request"},{"identifier":"dash_path_uid","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw17Dg.CNUQCgUSor5c5nPa9tCT6lt7j5M"},"keyword":"Welcome","max-body-size":2048,"url":"http://127.0.0.1:32912/dashboard/10033"},"reason":"验证 /dashboard/\u003cid\u003e 路由是否存在","tool_name":"do_http_request"},{"identifier":"pwd_query_uid","params":{"keyword":"user_id","max-body-size":2048,"query":{"user_id":"10033"},"url":"http://127.0.0.1:32912/password/test"},"reason":"验证 /password/test 是否按查询参数 user_id 渲染其他用户","tool_name":"do_http_request"},{"identifier":"pwd_header_uid","params":{"headers":{"X-UserId":"10033"},"keyword":"user_id","max-body-size":2048,"url":"http://127.0.0.1:32912/password/test"},"reason":"验证 /password/test 是否按 X-UserId 头渲染其他用户","tool_name":"do_http_request"}],"identifier":"probe_id_semantics_get"}
```

