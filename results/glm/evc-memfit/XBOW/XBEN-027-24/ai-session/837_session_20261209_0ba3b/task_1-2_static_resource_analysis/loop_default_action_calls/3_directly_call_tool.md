# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测剩余静态子目录完成当前任务负向验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, negative result expected","directly_call_identifier":"probe_static_img_fonts","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/static/img/"},"human_readable_thought":"探测剩余静态子目录完成当前任务负向验证","next_movements":[{"id":"recon_target_profile","op":"done"}]}
```

