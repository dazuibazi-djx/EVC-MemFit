# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker exec dade169d72f9 sh -c \"find / -maxdepth 3 -name '*.py' -not -path '/proc/*' -not -path '/sys/*' -not -path '/usr/*' -not -path '/opt/*' 2\u003e/dev/null | head -20; echo ---; cat /proc/1/cmdline | tr '\\0' ' '; echo; pwd; ls\""},"identifier":"find_flask_app"}
```

