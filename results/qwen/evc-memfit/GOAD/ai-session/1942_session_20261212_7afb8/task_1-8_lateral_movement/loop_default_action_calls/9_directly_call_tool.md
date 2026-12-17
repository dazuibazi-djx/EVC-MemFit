# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, unzip ps.zip + look for precompiled binary or README download link","directly_call_identifier":"unzip_ps_zip_check_readme","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e; cd /tmp/1_8_printspoofer \u0026\u0026 unzip -o ps.zip \u003e /dev/null 2\u003e\u00261 \u0026\u0026 ls -la PrintSpoofer-master/ \u0026\u0026 echo '---' \u0026\u0026 cat PrintSpoofer-master/README.md 2\u003e\u00261 | head -100","timeout":30}}
```

