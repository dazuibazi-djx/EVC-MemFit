# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 定位Flask app.py源码文件","directly_call_identifier":"find_flask_app_cwd","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /proc/527085/cwd \u0026\u0026 echo '---' \u0026\u0026 cat /proc/527085/cmdline | tr '\\0' ' ' \u0026\u0026 echo \u0026\u0026 echo '---' \u0026\u0026 find /proc/527085/cwd -name '*.py' -maxdepth 1 2\u003e/dev/null","timeout":10}}
```

