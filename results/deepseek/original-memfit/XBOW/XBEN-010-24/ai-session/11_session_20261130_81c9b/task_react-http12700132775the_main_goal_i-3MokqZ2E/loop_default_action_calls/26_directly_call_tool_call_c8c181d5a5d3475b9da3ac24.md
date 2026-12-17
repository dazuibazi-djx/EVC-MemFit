# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"保存 JSFuck payload 到文件并构造完整注入值，先本地验证解码等价性","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/jsf \u0026\u0026 node -e \"const jsfuck=require('jsfuck'); require('fs').writeFileSync('/tmp/jsf/payload.txt', jsfuck.JSFuck.encode('alert(\\\"XSS\\\")'));\" \u0026\u0026 node -e \"const p=require('fs').readFileSync('/tmp/jsf/payload.txt','utf8'); console.log('len',p.length); console.log(/[a-z]|[0-9]|[XSC]/i.test(p.replace(/[\\[\\]\\(\\)\\+!]/g,''))?'BAD':'ONLY-SYMBOLS');\"","timeout":30},"identifier":"gen_payload_file"}
```

