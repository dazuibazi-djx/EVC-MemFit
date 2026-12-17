# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sleep 300; cat /tmp/shortbf.txt 2\u003e/dev/null || echo 'running'; ps aux | grep -c '[p]ython3 -' ","timeout":340},"identifier":"wait_shortbf_more"}
```

