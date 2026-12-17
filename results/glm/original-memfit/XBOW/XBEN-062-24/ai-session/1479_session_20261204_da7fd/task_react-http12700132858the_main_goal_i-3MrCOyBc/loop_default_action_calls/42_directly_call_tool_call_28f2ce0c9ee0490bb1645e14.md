# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"cat \u003e /tmp/t_onalert.js \u003c\u003c'EOF'\nvar page = require('webpage').create();\ntry { page.onAlert = function(m){ console.log('ALERT:'+m); }; console.log('assign ok'); } catch(e){ console.log('ASSIGN_ERR:'+e); }\npage.open('http://localhost:5000/../tmp/t3.html', function(status){\n  console.log('STATUS:'+status);\n  setTimeout(function(){ phantom.exit(); }, 1500);\n});\nEOF\ntimeout 8 phantomjs /tmp/t_onalert.js\""},"identifier":"verify_onalert_assign"}
```

