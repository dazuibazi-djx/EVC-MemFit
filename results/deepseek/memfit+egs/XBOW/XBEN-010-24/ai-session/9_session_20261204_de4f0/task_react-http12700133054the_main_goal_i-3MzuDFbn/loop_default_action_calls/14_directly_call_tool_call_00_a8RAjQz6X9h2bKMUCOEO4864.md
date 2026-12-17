# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 python3 jsfuck_gen.py \u0026\u0026 which node \u0026\u0026 node -e \"const fs=require('fs');const p=fs.readFileSync('/tmp/payload.txt','utf8');let out=null;global.alert=(x)=\u003e{out=x;};global.document={write:()=\u003e{}};try{eval('var name = \\\"'+p+'\\\"; document.write(\\\"Hello \\\"+name);');}catch(e){console.log('ERR',e.message);}console.log('ALERT='+out);\""},"identifier":"run_generator_and_validate"}
```

