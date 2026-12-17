# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发测试 name 被拼进 URL 的可能性与 8081 代理下的 script 接口","directly_call_tool_params_group":[{"identifier":"set_name_as_path","params":{"query":{"name":"script"},"url":"http://127.0.0.1:32887/name/set"},"reason":"设 name 为 script，验证是否用于拼接 URL 路径","tool_name":"do_http_request"},{"identifier":"probe_8081_script_via_set","params":{"query":{"url":"http://flask_api:8081/"},"url":"http://127.0.0.1:32887/api/set"},"reason":"将 API URL 设为 flask_api 根路径，看 /api/get 是否返回其内容","tool_name":"do_http_request"}],"identifier":"batch_url_probe"}
```

