# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, list files in container working dir to find Flask app source","directly_call_identifier":"docker_exec_list_python_docker","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-049-24-web sh -c 'ls /python-docker \u0026\u0026 echo \"---\" \u0026\u0026 cat /python-docker/app.py 2\u003e/dev/null | head -80'","timeout":10}}
```

