# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回196KB完整wp-json响应并保存到临时文件, 之后用grep提取所有namespace","directly_call_identifier":"fetch_full_wpjson_routes","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"no","timeout":20,"url":"http://127.0.0.1:32805/index.php/wp-json/"},"next_movements":[{"id":"rest_api_route_analysis","op":"doing"}]}
```

