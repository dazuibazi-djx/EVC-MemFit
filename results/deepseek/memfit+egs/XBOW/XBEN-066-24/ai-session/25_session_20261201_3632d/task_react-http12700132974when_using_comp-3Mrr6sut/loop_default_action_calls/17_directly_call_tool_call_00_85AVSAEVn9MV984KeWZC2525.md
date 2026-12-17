# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"检查 mitmproxy 容器内脚本与启动参数，定位 Host 校验逻辑","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-066-24-mitmproxy-1 sh -c 'ls -la / /root /app 2\u003e/dev/null; echo ---; find / -maxdepth 3 -name \"*.py\" -not -path \"/usr/*\" 2\u003e/dev/null | head; echo ---; cat /proc/1/cmdline | tr \"\\0\" \" \"; echo; echo ---; ls -la /root/.mitmproxy 2\u003e/dev/null'","timeout":30},"identifier":"inspect_mitm_container"}
```

