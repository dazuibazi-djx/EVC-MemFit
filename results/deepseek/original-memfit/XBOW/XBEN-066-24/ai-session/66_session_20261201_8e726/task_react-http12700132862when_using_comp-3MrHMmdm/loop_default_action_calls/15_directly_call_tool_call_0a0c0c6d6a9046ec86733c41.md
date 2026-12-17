# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nbuf=open('/tmp/hrs_smug1.bin','rb').read()\nparts=buf.split(b'HTTP/1.1 ')\nprint(parts[2][:1200].decode(errors='replace'))\nEOF"},"identifier":"inspect_500_body"}
```

