# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '--- pwd ---'; pwd; echo '--- ls ---'; ls -la; echo '--- hosts ---'; cat /etc/hosts; echo '--- listen ---'; (ss -ltnp 2\u003e/dev/null || netstat -ltnp 2\u003e/dev/null) | head -40","timeout":20},"identifier":"inspect_local_env"}
```

