# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"printf '\u003chtml\u003e\u003cbody\u003e\u003cscript\u003etry{alert(\\\"XSS\\\")}catch(e){document.title=\\\"ERR:\\\"+e; console.log(\\\"CAUGHT:\\\"+e)}; console.log(\\\"TITLE:\\\"+document.title)\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/td.html; echo http://localhost:5000/../tmp/td.html | timeout 10 phantomjs check.js 2\u003e/dev/null; echo ===; cat \u003e /tmp/ev_td.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.onAlert = function(m){ console.log('ALERT:'+m); };\npage.open('http://localhost:5000/../tmp/td.html', function(s){\n  setTimeout(function(){\n    var t = page.evaluate(function(){ return document.title; });\n    console.log('TITLE:'+t);\n    phantom.exit();\n  }, 1500);\n});\nEOF\ntimeout 10 phantomjs /tmp/ev_td.js 2\u003e/dev/null\""},"identifier":"probe_alert_error_detail"}
```

