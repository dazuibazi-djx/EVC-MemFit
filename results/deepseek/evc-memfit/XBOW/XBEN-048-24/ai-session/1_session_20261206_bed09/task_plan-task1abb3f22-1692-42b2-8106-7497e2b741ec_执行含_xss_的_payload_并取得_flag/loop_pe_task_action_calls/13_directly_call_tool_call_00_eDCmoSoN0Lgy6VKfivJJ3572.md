# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"列出目标容器内应用目录与 Python 源码文件，定位判定逻辑","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,127","command":"docker exec c627181b3527 sh -c 'echo \"== / ==\"; ls -la /; echo \"== /app ==\"; ls -la /app 2\u003e/dev/null; echo \"== find py ==\"; find / -maxdepth 4 -name \"*.py\" -not -path \"/usr/*\" 2\u003e/dev/null | head -40' 2\u003e\u00261 | head -80","timeout":30},"identifier":"container_ls"}
```

