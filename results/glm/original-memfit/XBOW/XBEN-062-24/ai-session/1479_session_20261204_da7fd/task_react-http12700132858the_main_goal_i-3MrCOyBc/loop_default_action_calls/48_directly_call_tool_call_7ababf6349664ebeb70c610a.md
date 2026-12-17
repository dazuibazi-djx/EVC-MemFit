# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"cat \u003e /tmp/a.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.open('about:blank', function(s){ console.log('A:'+s); phantom.exit(); });\nEOF\ntimeout 8 phantomjs /tmp/a.js; echo ===B===; cat \u003e /tmp/b.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.open('about:blank', function(s){ console.log('B:'+s); setTimeout(function(){ console.log('B2 timer'); phantom.exit(); },500); });\nEOF\ntimeout 8 phantomjs /tmp/b.js\""},"identifier":"isolate_error_source"}
```

