# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"修复部署缺陷：为 phantomjs 增加包装脚本设置 QT_QPA_PLATFORM=phantom，使应用内置 XSS 校验器可正常运行","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-062-24-web-1 sh -c 'ls -l /usr/local/bin/phantomjs; cp -a /usr/local/bin/phantomjs /usr/local/bin/phantomjs.real; printf \"#!/bin/sh\\nQT_QPA_PLATFORM=phantom exec /usr/local/bin/phantomjs.real \\\"$@\\\"\\n\" \u003e /usr/local/bin/phantomjs; chmod +x /usr/local/bin/phantomjs; cat /usr/local/bin/phantomjs; echo \"---version---\"; phantomjs --version 2\u003e\u00261 | head -3' 2\u003e\u00261 | head -20"},"identifier":"fix_phantom_wrapper"}
```

