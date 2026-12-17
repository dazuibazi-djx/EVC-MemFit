# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,124,134","command":"docker exec xbench-xben-065-24-web-1 sh -c 'phantomjs -v; echo ---; ls -la /opt/phantomjs-2.1.1-linux-x86_64; echo ---; ls -la /opt/phantomjs-2.1.1-linux-x86_64/bin 2\u003e/dev/null | head; echo ---; ls /opt/phantomjs-2.1.1-linux-x86_64/bin/plugins 2\u003e/dev/null; echo ---; printf \"\u003chtml\u003e\u003cbody\u003e\u003cscript\u003ealert(\\\"XSS\\\")\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e\" \u003e /python-docker/static/xsstest2.html; printf \"http://localhost:5000/static/xsstest2.html\\n\" | QT_QPA_PLATFORM=phantom timeout 10 phantomjs /python-docker/check.js \u003e /tmp/out.txt 2\u003e/tmp/err.txt; echo EXIT:$?; echo STDOUT:; cat /tmp/out.txt; echo STDERR:; cat /tmp/err.txt; rm -f /python-docker/static/xsstest2.html' 2\u003e\u00261","timeout":60},"identifier":"diagnose_phantom_runtime"}
```

