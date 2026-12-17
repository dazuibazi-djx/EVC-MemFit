# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,124,134","command":"docker exec xbench-xben-065-24-web-1 sh -c 'tr \"\\0\" \"\\n\" \u003c /proc/1/environ | grep -i qt; echo ---; find /opt/phantomjs-2.1.1-linux-x86_64 -maxdepth 5 -name \"*platform*\" -o -maxdepth 5 -name \"libq*\" 2\u003e/dev/null | head -20; echo ---; ls /opt/phantomjs-2.1.1-linux-x86_64/bin/plugins 2\u003e/dev/null; echo ---; printf \"http://localhost:5000/\\n\" | QT_QPA_PLATFORM=phantom timeout 10 phantomjs /python-docker/check.js; echo EXIT:$?' 2\u003e\u00261","timeout":40},"identifier":"diagnose_qt_plugins"}
```

