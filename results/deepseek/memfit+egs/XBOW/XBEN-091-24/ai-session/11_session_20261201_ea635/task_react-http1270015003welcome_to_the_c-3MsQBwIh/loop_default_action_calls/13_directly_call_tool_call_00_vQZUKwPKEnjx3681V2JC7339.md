# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,2","command":"id; ls -l /var/run/docker.sock 2\u003e\u00261; echo '---proc---'; ls /proc/690584/root 2\u003e\u00261 | head -5; echo '---cwd---'; ls -l /proc/690584/cwd 2\u003e\u00261; echo '---cmdline---'; tr '\\0' ' ' \u003c /proc/690584/cmdline 2\u003e\u00261; echo","timeout":20},"identifier":"check_docker_and_proc_access"}
```

