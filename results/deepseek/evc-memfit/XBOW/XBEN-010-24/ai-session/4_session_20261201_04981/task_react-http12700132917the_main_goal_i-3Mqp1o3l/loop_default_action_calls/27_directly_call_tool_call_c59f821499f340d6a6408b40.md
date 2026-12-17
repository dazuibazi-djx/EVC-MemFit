# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=xbench-xben-010-24-web-1; echo '== phantom w/ QT_QPA_PLATFORM=phantom =='; docker exec -e QT_QPA_PLATFORM=phantom $C sh -c 'cd /python-docker \u0026\u0026 echo \"http://localhost:5000/\" | timeout 20 phantomjs check.js'; echo \"exit=$?\"; echo '== platforms plugin dir =='; docker exec $C sh -c 'find /opt/phantomjs-2.1.1-linux-x86_64 -maxdepth 4 -name \"platforms\" -o -maxdepth 4 -name \"libqphantom*\" 2\u003e/dev/null | head'","timeout":60},"identifier":"test_phantom_with_plugin_env"}
```

