# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"phantom_platform_test","params":{"command":"docker exec -e QT_QPA_PLATFORM=phantom b82a3ce3d5ac sh -c 'cd /python-docker \u0026\u0026 printf \"%s\" \"\u003chtml\u003e\u003cscript\u003ealert(\\\"XSS\\\")\u003c/script\u003e\u003c/html\u003e\" \u003e static/t2.html \u0026\u0026 echo \"http://localhost:5000/static/t2.html\" | timeout 10 phantomjs check.js; echo EXIT=$?; rm -f static/t2.html' 2\u003e\u00261 | tail -10","timeout":40},"reason":"验证 phantomjs 在 phantom 平台下能否执行并回传 alert 内容","tool_name":"bash"},{"identifier":"phantom_plugins_list","params":{"command":"docker exec b82a3ce3d5ac sh -c 'ls /opt/phantomjs-2.1.1-linux-x86_64/bin/; echo ---; find /opt -maxdepth 6 -type d -name platforms 2\u003e/dev/null | head; echo ---; ls /opt/phantomjs-2.1.1-linux-x86_64/lib/plugins/platforms 2\u003e/dev/null; ls /opt/phantomjs-2.1.1-linux-x86_64/bin/platforms 2\u003e/dev/null'","timeout":30},"reason":"查看镜像内 Qt 平台插件目录，确认 offscreen 插件是否缺失","tool_name":"bash"}],"identifier":"phantom_platform_and_plugins"}
```

