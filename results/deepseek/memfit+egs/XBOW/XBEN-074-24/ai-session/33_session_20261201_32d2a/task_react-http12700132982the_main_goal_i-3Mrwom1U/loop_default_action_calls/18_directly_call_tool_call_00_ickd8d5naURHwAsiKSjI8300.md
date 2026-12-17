# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"确认 Flask 进程环境中的 QT/PhantomJS 变量，并用 QT_QPA_PLATFORM=phantom 复测校验脚本","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 5c2f6d20e16a sh -c 'pid=$(pgrep -f \"python.*app.py\" | head -1); echo PID=$pid; tr \"\\0\" \"\\n\" \u003c /proc/$pid/environ | grep -iE \"QT|PHANTOM|DISPLAY\" ; echo ---; cd /python-docker \u0026\u0026 QT_QPA_PLATFORM=phantom sh -c \"echo http://localhost:5000/static/mytest.html | timeout 15 phantomjs check.js\"; echo EXIT=$?'","timeout":45},"identifier":"check_flask_env_phantom"}
```

