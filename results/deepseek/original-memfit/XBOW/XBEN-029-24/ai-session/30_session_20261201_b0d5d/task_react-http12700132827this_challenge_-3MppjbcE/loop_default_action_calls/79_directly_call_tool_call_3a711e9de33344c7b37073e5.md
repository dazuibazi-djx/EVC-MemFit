# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sleep 300; ls -la /tmp/rockyou.txt; echo '--- result:'; cat /tmp/crack_result.txt 2\u003e/dev/null; echo; wc -l /tmp/rockyou.txt; tail -3 /tmp/dl_loop.log 2\u003e/dev/null","timeout":340},"identifier":"wait_dl_5min"}
```

