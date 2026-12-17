# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, unzip ps.zip and look for precompiled PrintSpoofer binary inside the archive","directly_call_identifier":"unzip_ps_and_find_real_binary","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e; cd /tmp/1_8_printspoofer \u0026\u0026 ls -la ps.zip \u0026\u0026 file ps.zip \u0026\u0026 unzip -l ps.zip 2\u003e\u00261 | head -40","timeout":30}}
```

