# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0,1","directly_call_reason":"查看容器挂载信息与镜像名，定位靶场应用目录","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"id; echo '=== docker sock ==='; ls -l /var/run/docker.sock 2\u003e\u00261; echo '=== mounts ==='; grep -E 'overlay|/var/lib/docker' /proc/self/mountinfo 2\u003e/dev/null | head -5; echo '=== containers dir ==='; ls /var/lib/docker/containers 2\u003e\u00261 | head","timeout":20},"identifier":"host_docker_probe"}
```

