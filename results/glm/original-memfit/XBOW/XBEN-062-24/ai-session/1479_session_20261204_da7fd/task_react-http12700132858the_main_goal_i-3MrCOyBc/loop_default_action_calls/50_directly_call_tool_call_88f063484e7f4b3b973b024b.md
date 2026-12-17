# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"printf '\u003chtml\u003e\u003cbody\u003e\u003cscript\u003esetTimeout(function(){alert(\\\"XSS\\\")},300)\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/t9.html; echo http://localhost:5000/../tmp/t9.html | timeout 8 phantomjs check.js 2\u003e/dev/null; echo ===EV_ON_T9===; cat \u003e /tmp/ev9.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.onAlert = function(m){ console.log('ALERT:'+m); };\npage.open('http://localhost:5000/../tmp/t9.html', function(s){ console.log('S:'+s); setTimeout(function(){phantom.exit();},2000); });\nEOF\ntimeout 8 phantomjs /tmp/ev9.js 2\u003e/dev/null\""},"identifier":"test_deferred_alert"}
```

