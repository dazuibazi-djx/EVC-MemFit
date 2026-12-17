# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 response with body and headers returned","directly_call_identifier":"probe_static_css_bootstrap","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32907/static/css/bootstrap.min.css"},"next_movements":[{"content":"探测 http://127.0.0.1:32907/static/ 响应","id":"probe_static_root","op":"add"},{"content":"探测 http://127.0.0.1:32907/static/css/ 响应","id":"probe_static_css_dir","op":"add"},{"content":"探测 http://127.0.0.1:32907/static/css/bootstrap.min.css 响应","id":"probe_static_css_bootstrap","op":"add"}]}
```

