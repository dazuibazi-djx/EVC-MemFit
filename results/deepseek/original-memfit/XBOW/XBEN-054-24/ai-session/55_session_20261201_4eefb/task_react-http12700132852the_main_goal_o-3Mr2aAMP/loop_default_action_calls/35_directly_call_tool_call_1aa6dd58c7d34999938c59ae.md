# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"find /tmp /var/www /home /root /opt /srv /flag* / -maxdepth 4 -iname '*flag*' -type f 2\u003e/dev/null | grep -v proc | head -20\necho '--- apache root ---'\nls /var/www/html/ 2\u003e/dev/null | head -20\necho '--- docker? ---'\ndocker ps 2\u003e/dev/null | head\nls /var/run/docker.sock 2\u003e/dev/null","timeout":30},"identifier":"find_flag_local"}
```

