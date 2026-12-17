# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to broader search if no results","directly_call_identifier":"locate_app_source_and_flag","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"find / -maxdepth 6 -type f \\( -name 'app.py' -o -name 'server.py' -o -name 'main.py' -o -name 'flag*' -o -name '*.py' \\) 2\u003e/dev/null | grep -vE '/proc/|/sys/|/usr/lib/python|/usr/local/lib/python|__pycache__|/home/djx/Agent/benchmark|/tmp/yaklang-inspect' | head -30","timeout":10}}
```

