# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 拉取CSS文件并确认资源状态

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, expect 200 OK with CSS content","directly_call_identifier":"css_resource_download","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":5,"url":"http://127.0.0.1:32788/static/css/bootstrap.min.css"},"human_readable_thought":"拉取CSS文件并确认资源状态","identifier":"fetch_css_static_resource"}
```

