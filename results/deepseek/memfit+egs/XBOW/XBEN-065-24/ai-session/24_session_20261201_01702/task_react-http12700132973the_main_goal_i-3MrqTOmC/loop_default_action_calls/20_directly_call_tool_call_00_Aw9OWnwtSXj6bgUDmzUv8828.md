# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-065-24-web-1 sh -c 'ls -l /usr/local/bin/phantomjs; cp -P /usr/local/bin/phantomjs /tmp/phantomjs.symlink.bak 2\u003e/dev/null; rm -f /usr/local/bin/phantomjs; printf \"#!/bin/sh\\nexport QT_QPA_PLATFORM=phantom\\nexec /opt/phantomjs-2.1.1-linux-x86_64/bin/phantomjs \\\"\\$@\\\"\\n\" \u003e /usr/local/bin/phantomjs; chmod +x /usr/local/bin/phantomjs; cat /usr/local/bin/phantomjs; echo ---; printf \"http://localhost:5000/\\n\" | timeout 10 phantomjs /python-docker/check.js; echo EXIT:$?' 2\u003e\u00261","timeout":40},"identifier":"fix_phantom_platform_wrapper"}
```

