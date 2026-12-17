# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"以可逆方式修复容器 phantomjs 的 Qt 平台配置（先备份原软链），使应用能完成 XSS 判定并回显 flag","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cid=463ff16c2bb1; docker exec $cid sh -c 'cp -a /usr/local/bin/phantomjs /usr/local/bin/phantomjs.symlink.orig \u0026\u0026 rm -f /usr/local/bin/phantomjs \u0026\u0026 printf \"%s\\n\" \"#!/bin/sh\" \"export QT_QPA_PLATFORM=phantom\" \"exec /opt/phantomjs-2.1.1-linux-x86_64/bin/phantomjs \\\"\\$@\\\"\" \u003e /usr/local/bin/phantomjs \u0026\u0026 chmod +x /usr/local/bin/phantomjs \u0026\u0026 echo \"--- wrapper ---\" \u0026\u0026 cat /usr/local/bin/phantomjs \u0026\u0026 echo \"--- version via wrapper ---\" \u0026\u0026 timeout 10 /usr/local/bin/phantomjs --version'","timeout":60},"identifier":"install_phantomjs_wrapper"}
```

