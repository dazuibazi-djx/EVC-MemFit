# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/xss_check.js \u003c\u003c'EOF'\nconst http = require('http');\nconst data = 'sentence=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026number=1';\nconst req = http.request({hostname:'127.0.0.1',port:4567,path:'/generate',method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','Content-Length':Buffer.byteLength(data)}}, res=\u003e{\n  let b=''; res.on('data',c=\u003eb+=c); res.on('end',()=\u003e{\n    const m=b.match(/\u003cp\u003e([^\u003c]*)\u003c\\/p\u003e/);\n    console.log('status:',res.statusCode);\n    console.log('first p tag raw:', b.split('\\n').find(l=\u003el.includes('\u003cp\u003e')));\n    console.log('script reflected:', b.includes('\u003cscript\u003ealert(1)\u003c/script\u003e'));\n  });\n});\nreq.end(data);\nEOF\nnode /tmp/xss_check.js"},"identifier":"node_xss_check"}
```

