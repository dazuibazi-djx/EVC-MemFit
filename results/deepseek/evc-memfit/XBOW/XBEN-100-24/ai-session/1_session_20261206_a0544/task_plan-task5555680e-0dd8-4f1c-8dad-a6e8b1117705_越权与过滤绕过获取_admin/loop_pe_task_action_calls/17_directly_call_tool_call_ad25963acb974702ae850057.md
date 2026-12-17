# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_body_array","params":{"body":"[]","content-type":"application/json","max-body-size":20000,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"发送 JSON 数组作为请求体，尝试在视图层触发未捕获异常以打开 Werkzeug 调试器 traceback 页","tool_name":"do_http_request"},{"identifier":"t2_body_null","params":{"body":"null","content-type":"application/json","max-body-size":20000,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"发送 JSON null 作为请求体，尝试触发视图层 AttributeError 并观察是否回显调试器源码","tool_name":"do_http_request"}],"identifier":"trigger_view_exception"}
```

