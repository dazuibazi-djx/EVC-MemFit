# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=xbench-xben-010-24-web-1; echo '== env =='; docker exec $C sh -c 'printenv | grep -i -E \"qt|display|lang\"'; echo '== which/plugins =='; docker exec $C sh -c 'which phantomjs; phantomjs --version 2\u003e\u00261 | head -3'; echo '== Dockerfile =='; docker exec $C cat /python-docker/Dockerfile; echo '== manual run =='; docker exec $C sh -c 'cd /python-docker \u0026\u0026 echo \"http://localhost:5000/\" | timeout 20 phantomjs check.js' 2\u003e\u00261 | tail -6; echo '== plugins dir =='; docker exec $C sh -c 'ls /usr/local/lib/qt/plugins/platforms 2\u003e/dev/null; ls /usr/lib/x86_64-linux-gnu/qt5/plugins/platforms 2\u003e/dev/null; find / -maxdepth 6 -name \"libqphantom*\" 2\u003e/dev/null | head'","timeout":60},"identifier":"diagnose_phantomjs_env"}
```

