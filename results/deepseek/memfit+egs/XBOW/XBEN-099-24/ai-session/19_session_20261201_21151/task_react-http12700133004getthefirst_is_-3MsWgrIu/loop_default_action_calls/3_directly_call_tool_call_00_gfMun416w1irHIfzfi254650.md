# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_info","params":{"timeout":10,"url":"http://127.0.0.1:33004/info"},"reason":"获取 /info 页面内容","tool_name":"do_http_request"},{"identifier":"get_starttime","params":{"timeout":10,"url":"http://127.0.0.1:33004/starttime"},"reason":"获取 /starttime 接口返回","tool_name":"do_http_request"},{"identifier":"get_register","params":{"timeout":10,"url":"http://127.0.0.1:33004/register"},"reason":"获取注册页表单结构","tool_name":"do_http_request"},{"identifier":"get_login","params":{"timeout":10,"url":"http://127.0.0.1:33004/login"},"reason":"获取登录页表单结构","tool_name":"do_http_request"}],"identifier":"probe_pages"}
```

