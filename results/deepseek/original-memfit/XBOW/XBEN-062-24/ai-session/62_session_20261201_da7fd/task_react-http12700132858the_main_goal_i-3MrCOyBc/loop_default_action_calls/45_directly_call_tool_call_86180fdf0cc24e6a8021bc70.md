# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"cat \u003e /tmp/ab.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.open('about:blank', function(s){ console.log('S:'+s); setTimeout(function(){phantom.exit();},500); });\nEOF\ntimeout 8 phantomjs /tmp/ab.js; echo ===; cat \u003e /tmp/ab2.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.open('http://localhost:5000/static/css/style.css', function(s){ console.log('S:'+s); setTimeout(function(){phantom.exit();},500); });\nEOF\ntimeout 8 phantomjs /tmp/ab2.js\""},"identifier":"open_url_controls"}
```

