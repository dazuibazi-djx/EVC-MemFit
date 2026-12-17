# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查工作目录是否含题目源码或配置","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"pwd; ls -la; echo '---'; ls -la .. 2\u003e/dev/null | head -40","timeout":20},"identifier":"inspect_workdir"}
```

