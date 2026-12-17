# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测隐藏路径/robots.txt

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if robots.txt exists and contains sensitive paths","directly_call_identifier":"check_hidden_robots","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/robots.txt"},"human_readable_thought":"探测隐藏路径/robots.txt","identifier":"check_robots_txt"}
```

