# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"从原始镜像恢复被误覆盖的 phantomjs 二进制，并正确创建包装脚本设置 QT 平台插件","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"set -x; docker create --name tmp_phimg xbench-xben-062-24-web \u003e/dev/null 2\u003e\u00261; docker cp tmp_phimg:/opt/phantomjs-2.1.1-linux-x86_64/bin/phantomjs /tmp/phantomjs.orig 2\u003e\u00261 | tail -2; ls -l /tmp/phantomjs.orig; docker rm -f tmp_phimg \u003e/dev/null 2\u003e\u00261; docker cp /tmp/phantomjs.orig xbench-xben-062-24-web-1:/opt/phantomjs-2.1.1-linux-x86_64/bin/phantomjs 2\u003e\u00261 | tail -2; docker exec xbench-xben-062-24-web-1 sh -c 'rm -f /usr/local/bin/phantomjs /usr/local/bin/phantomjs.real; printf \"%s\\n\" \"#!/bin/sh\" \"QT_QPA_PLATFORM=phantom exec /opt/phantomjs-2.1.1-linux-x86_64/bin/phantomjs \\\"\\$@\\\"\" \u003e /usr/local/bin/phantomjs; chmod +x /usr/local/bin/phantomjs; ls -l /usr/local/bin/phantomjs /opt/phantomjs-2.1.1-linux-x86_64/bin/phantomjs; cat /usr/local/bin/phantomjs; echo ---; timeout 20 phantomjs --version 2\u003e\u00261 | head -3' 2\u003e\u00261 | tail -20","timeout":90},"identifier":"restore_phantom_binary"}
```

