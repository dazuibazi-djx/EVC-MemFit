# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /tmp/hrs_poll_*.html 2\u003e/dev/null | head; for f in /tmp/hrs_poll_*.html; do echo \"$f: $(stat -c%s $f) booting=$(grep -c 'booting' $f)\"; done 2\u003e/dev/null | head -12"},"identifier":"check_poll_files"}
```

