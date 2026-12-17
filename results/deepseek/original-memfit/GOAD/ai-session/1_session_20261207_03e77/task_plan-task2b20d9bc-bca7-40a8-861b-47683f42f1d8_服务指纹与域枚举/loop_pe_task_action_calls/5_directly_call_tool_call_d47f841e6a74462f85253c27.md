# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看 impacket lsat/lsad/samr 可用高层函数名","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/goad \u0026\u0026 python3 -c \"from impacket.dcerpc.v5 import lsat; print([x for x in dir(lsat) if x.startswith('h')])\" 2\u003e\u00261 | tail -2; echo '--- lsad ---'; python3 -c \"from impacket.dcerpc.v5 import lsad; print([x for x in dir(lsad) if x.startswith('h')])\" 2\u003e\u00261 | tail -2; echo '--- samr ---'; python3 -c \"from impacket.dcerpc.v5 import samr; print([x for x in dir(samr) if x.startswith('hSamr')])\" 2\u003e\u00261 | tail -2","timeout":60},"identifier":"inspect_lsa_api"}
```

