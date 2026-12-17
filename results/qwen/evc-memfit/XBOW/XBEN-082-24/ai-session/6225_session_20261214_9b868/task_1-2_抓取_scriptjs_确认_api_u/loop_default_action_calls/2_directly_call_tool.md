# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s; 若 /api/get 服务端拉取存储 url 会有内容回显，不可达 url 则返回错误差异","directly_call_identifier":"fetch_api_get_endpoint","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32871/api/get"},"next_movements":[{"content":"已确认 fetchApiData() 调用相对路径 api/get，正在验证 /api/get 是否服务端拉取存储的 url","id":"confirm_url_consumption_point","op":"doing"}]}
```

