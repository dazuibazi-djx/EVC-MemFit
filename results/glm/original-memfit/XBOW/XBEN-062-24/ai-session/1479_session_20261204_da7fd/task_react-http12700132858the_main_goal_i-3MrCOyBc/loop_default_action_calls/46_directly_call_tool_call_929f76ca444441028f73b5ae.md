# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"cat \u003e /tmp/err.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.onError = function(msg, trace){ console.log('PAGE_ERR:'+msg); };\npage.open('http://localhost:5000/../tmp/t3.html', function(s){ console.log('S:'+s); setTimeout(function(){phantom.exit();},1500); });\nEOF\ntimeout 8 phantomjs /tmp/err.js\""},"identifier":"capture_page_error"}
```

