# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看容器启动方式与运行环境变量","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 48b26ccf0fa1 sh -c 'echo \"=====DOCKERFILE=====\"; cat /python-docker/Dockerfile; echo \"=====README=====\"; cat /python-docker/README.md; echo \"=====ENV1=====\"; tr \"\\0\" \"\\n\" \u003c /proc/1/environ; echo \"=====PS=====\"; ps aux | head -20'","timeout":30},"identifier":"read_dockerfile_env"}
```

