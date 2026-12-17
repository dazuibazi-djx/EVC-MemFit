# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发触发 /api/set 的 fetch：一次设置 flask_api URL 让 flask_api 拉取自身 script；读取 name 存储值，确认 name 是否为 fetch 主机名（三容器关系图提示）","directly_call_tool_params_group":[{"identifier":"set_url_api_again","params":{"query":{"url":"http://flask_api:8081/script"},"url":"http://127.0.0.1:32887/api/set"},"reason":"重新设置 API URL 触发 flask_api 内部 fetch，配合 name=flask_app 验证脚本执行链","tool_name":"do_http_request"},{"identifier":"read_name_after_set","params":{"url":"http://127.0.0.1:32887/name/get"},"reason":"确认 name 当前值","tool_name":"do_http_request"}],"identifier":"batch_trigger_chain"}
```

