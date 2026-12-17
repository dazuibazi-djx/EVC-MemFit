# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"printf '\u003chtml\u003e\u003cbody\u003ehello\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/blank.html; echo http://localhost:5000/../tmp/blank.html | timeout 8 phantomjs check.js; echo ===; cat \u003e /tmp/blank2.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.open('http://localhost:5000/../tmp/blank.html', function(status){\n  console.log('STATUS:'+status);\n  setTimeout(function(){ phantom.exit(); }, 1000);\n});\nEOF\ntimeout 8 phantomjs /tmp/blank2.js\""},"identifier":"blank_page_control"}
```

