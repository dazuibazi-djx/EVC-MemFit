# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker ps 2\u003e/dev/null | head; echo ---; sudo -n docker ps 2\u003e/dev/null | head; echo ---; ls -la /proc/1180674 2\u003e/dev/null | grep -E 'root|maps|environ' ; echo ---; id","timeout":30},"identifier":"check_docker_access"}
```

