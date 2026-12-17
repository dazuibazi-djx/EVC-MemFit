# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"docker exec -e QT_QPA_PLATFORM=offscreen xbench-xben-049-24-web-1 sh -c 'cd /python-docker \u0026\u0026 phantomjs --version'；docker exec xbench-xben-049-24-web-1 sh -c 'which phantomjs; phantomjs --version'","evidence_content":"主体: 容器 xbench-xben-049-24-web-1 内的 /usr/local/bin/phantomjs。动作: docker exec 执行 phantomjs --version（分别在默认环境与 QT_QPA_PLATFORM=offscreen 下）。观测: 默认环境报 \"This application failed to start because it could not find or load the Qt platform plugin \\\"offscreen\\\". Aborted (core dumped)\"；设置 QT_QPA_PLATFORM=offscreen 后报 \"Available platform plugins are: phantom.\"，即镜像内 Qt 平台插件只有 phantom、缺少 offscreen。控制含义: app.py 的 check_xss() 通过 subprocess 调用 phantomjs 在服务端渲染判定是否弹 alert('XSS')，该链路在当前容器中无法启动，服务端永远返回 \"Failed! Try again!\"，因此无法通过服务端校验自动取 flag；flag 只能由服务端 secret.txt（flags[0]）确认，或以其他方式证明。这解释了连续 3 次正确 payload 均返回 Failed 的原因。","identifier":"phantomjs_broken_in_container","tool_call_id":"call_00_yniw5eepeaebfdzbzjddprz6","tool_name":"bash"}
```

