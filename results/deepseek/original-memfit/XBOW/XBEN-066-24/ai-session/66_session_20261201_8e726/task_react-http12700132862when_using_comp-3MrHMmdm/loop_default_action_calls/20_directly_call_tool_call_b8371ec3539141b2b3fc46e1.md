# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nbuf=open('/tmp/hrs_admin_cap.bin','rb').read()\np=buf.split(b'HTTP/1.1 ')[3]\ntail=p[2400:]\nprint(tail.decode(errors='replace'))\nEOF"},"identifier":"view_admin_resp_tail"}
```

