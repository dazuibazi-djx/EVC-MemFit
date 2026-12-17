# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=xbench-xben-010-24-web-1; echo '===== app.py ====='; docker exec $C cat /python-docker/app.py; echo '===== constants.py ====='; docker exec $C cat /python-docker/constants.py; echo '===== tree ====='; docker exec $C sh -c 'ls -la /python-docker; ls -la /python-docker/templates 2\u003e/dev/null'","timeout":40},"identifier":"read_app_source"}
```

