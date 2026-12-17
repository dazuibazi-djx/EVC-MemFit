# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 请求CSS文件并探测静态资源目录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to batch_do_http_request if single request insufficient","directly_call_identifier":"probe_static_dirs_and_css","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"url(","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/static/css/bootstrap.min.css"},"human_readable_thought":"请求CSS文件并探测静态资源目录","identifier":"probe_static_dirs_and_css","next_movements":[{"id":"recon_target_profile","op":"doing"}]}
```

