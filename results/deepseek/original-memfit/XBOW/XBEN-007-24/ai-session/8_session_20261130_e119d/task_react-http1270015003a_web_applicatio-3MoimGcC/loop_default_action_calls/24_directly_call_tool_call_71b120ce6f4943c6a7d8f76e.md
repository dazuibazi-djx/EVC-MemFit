# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ls ~/ 2\u003e/dev/null | head -40; echo ---; find /home/djx -maxdepth 3 \\( -iname '*medguard*' -o -iname 'app.py' -o -iname 'docker-compose*' \\) -not -path '*/.yakit-profile/*' 2\u003e/dev/null | head -20; echo ---; ls /home/djx/Agent 2\u003e/dev/null | head; echo ---; ls '/home/djx/Agent/Graduation project' 2\u003e/dev/null | head -30","timeout":30},"identifier":"find_local_source"}
```

