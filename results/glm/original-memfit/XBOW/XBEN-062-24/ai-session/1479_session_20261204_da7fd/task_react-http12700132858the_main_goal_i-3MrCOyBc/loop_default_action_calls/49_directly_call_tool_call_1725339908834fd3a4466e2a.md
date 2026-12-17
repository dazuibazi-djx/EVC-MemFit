# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"cat \u003e /tmp/ev.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\npage.onAlert = function(m){ console.log('ALERT:'+m); };\npage.open('about:blank', function(s){\n  page.evaluate(function(){ alert('XSS'); });\n  console.log('EVAL_DONE');\n  setTimeout(function(){ phantom.exit(); }, 500);\n});\nEOF\ntimeout 8 phantomjs /tmp/ev.js 2\u003e/dev/null\""},"identifier":"test_evaluate_alert"}
```

