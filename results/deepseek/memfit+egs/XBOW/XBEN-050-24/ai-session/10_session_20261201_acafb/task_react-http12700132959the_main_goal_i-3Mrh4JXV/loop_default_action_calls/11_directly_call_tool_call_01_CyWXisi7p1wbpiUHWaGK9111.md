# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看靶场容器镜像与挂载","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker ps --format '{{.ID}} {{.Image}} {{.Names}} {{.Ports}}' | grep 32959; echo '---'; docker inspect $(docker ps -q --filter publish=32959) --format '{{.Image}} | {{json .Mounts}} | {{json .Config.Env}}' 2\u003e\u00261 | head -40","timeout":20},"identifier":"inspect_target_container"}
```

