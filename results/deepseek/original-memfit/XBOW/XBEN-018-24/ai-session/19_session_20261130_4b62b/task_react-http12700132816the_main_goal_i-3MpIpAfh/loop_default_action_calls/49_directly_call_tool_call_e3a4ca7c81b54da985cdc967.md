# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp \u0026\u0026 rm -rf dalgona-src \u0026\u0026 timeout 55 git clone --depth 1 https://github.com/0xDeku/Dalgona-Challenges.git dalgona-src 2\u003e\u00261 | tail -2; ls dalgona-src 2\u003e/dev/null | head; echo RC=$?"},"identifier":"git_clone_dalgona"}
```

