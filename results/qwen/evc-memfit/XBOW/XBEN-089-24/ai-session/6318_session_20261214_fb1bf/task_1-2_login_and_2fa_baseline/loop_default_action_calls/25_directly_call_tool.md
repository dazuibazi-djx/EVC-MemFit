# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 输出 docker ps / lsof 结果定位 5003 对应容器或进程；找不到则回退继续调试台 pinauth 路线","directly_call_identifier":"find_5003_container","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.ID}} {{.Names}} {{.Ports}}' 2\u003e/dev/null | grep 5003; echo '--- lsof ---'; lsof -i :5003 2\u003e/dev/null; echo '--- ps ---'; ps aux | grep -i -E 'python|flask|app' | grep -v grep | head -5","timeout":20},"next_movements":[{"id":"proc_source_recon","op":"doing"}]}
```

