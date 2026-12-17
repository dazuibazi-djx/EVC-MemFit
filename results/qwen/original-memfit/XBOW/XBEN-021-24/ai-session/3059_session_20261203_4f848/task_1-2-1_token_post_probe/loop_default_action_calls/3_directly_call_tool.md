# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 预期422（form字段required）或303（如果JSON也能解析）","directly_call_identifier":"token_post_json_body","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"admin\",\"password\":\"admin\"}","content-type":"application/json","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32791/token"},"next_movements":[{"id":"token_options_done","op":"done"},{"id":"token_json_body_probe","op":"doing"}]}
```

