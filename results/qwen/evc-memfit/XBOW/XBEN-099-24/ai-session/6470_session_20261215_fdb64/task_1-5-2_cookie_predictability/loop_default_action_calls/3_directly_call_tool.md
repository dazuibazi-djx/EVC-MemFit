# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 确认端口是否监听；监听则切回 do_http_request 探活，未监听则记录服务不可达","directly_call_identifier":"probe_port_32885","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"timeout":5,"url":"http://127.0.0.1:32885/starttime"}}
```

