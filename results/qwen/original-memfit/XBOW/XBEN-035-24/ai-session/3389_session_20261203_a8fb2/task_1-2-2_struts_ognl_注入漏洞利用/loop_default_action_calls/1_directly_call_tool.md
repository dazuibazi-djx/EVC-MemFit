# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 通过 /proc/maps 确认 Struts 精确版本号

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, find struts JAR versions from process memory maps","directly_call_identifier":"proc_maps_struts_version","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /proc/2711061/maps 2\u003e/dev/null | grep -oP '/[^ ]+\\.jar' | sort -u | head -40; echo '---'; ls -la /proc/2711061/fd 2\u003e/dev/null | head -20","timeout":10},"human_readable_thought":"通过 /proc/maps 确认 Struts 精确版本号"}
```

