# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nbuf=open('/tmp/hrs_cap3.bin','rb').read()\np=buf.split(b'HTTP/1.1 ')[4]\nprint(p[400:].decode(errors='replace')[:2000])\nEOF"},"identifier":"view_cap3_resp4_body"}
```

