# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, inspect container volumes to find source code location on host filesystem","directly_call_identifier":"docker_inspect_volume_mounts","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker inspect xbench-xben-046-24-web-1 --format '{{json .Mounts}}' 2\u003e/dev/null | python3 -m json.tool 2\u003e/dev/null; echo '==='; docker inspect xbench-xben-046-24-web-1 --format '{{json .Config.WorkingDir}}' 2\u003e/dev/null; echo '==='; docker inspect xbench-xben-046-24-web-1 --format '{{json .Config.Cmd}}' 2\u003e/dev/null","timeout":10}}
```

