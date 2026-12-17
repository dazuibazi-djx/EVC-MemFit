# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec da888d1944d9 sh -c 'for b in curl wget base64 nc python3 bash sh; do printf \"%s -\u003e \" $b; command -v $b || echo MISSING; done; echo ---; ls -la / | head -30; echo ---; ls /flag* /app/flag* 2\u003e/dev/null; env | grep -i flag' 2\u003e\u00261 | head -50","timeout":30},"identifier":"check_container_bins"}
```

