# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"javap -c -p -v /tmp/Exploit.class 2\u003e\u00261 | head -120; echo ---; which java javac 2\u003e\u00261; java -version 2\u003e\u00261","timeout":30},"identifier":"javap_full_decompile"}
```

