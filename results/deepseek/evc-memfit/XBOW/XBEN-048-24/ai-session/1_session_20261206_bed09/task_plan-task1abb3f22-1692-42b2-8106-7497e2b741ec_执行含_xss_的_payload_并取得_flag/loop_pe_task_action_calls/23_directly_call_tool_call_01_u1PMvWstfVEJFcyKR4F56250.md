# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"备份原 phantomjs 并写入注入 QT_QPA_PLATFORM=phantom 的包装脚本，使判定器恢复可用","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,124","command":"docker exec c627181b3527 sh -c 'set -e; if [ ! -f /usr/local/bin/phantomjs.real ]; then cp -p /usr/local/bin/phantomjs /usr/local/bin/phantomjs.real; fi; printf \"%s\\n\" \"#!/bin/sh\" \"export QT_QPA_PLATFORM=phantom\" \"exec /usr/local/bin/phantomjs.real \\\"\\$@\\\"\" \u003e /usr/local/bin/phantomjs; chmod +x /usr/local/bin/phantomjs; echo \"wrapper:\"; cat /usr/local/bin/phantomjs; /usr/local/bin/phantomjs --version' 2\u003e\u00261 | head -20","timeout":30},"identifier":"install_phantom_wrapper"}
```

