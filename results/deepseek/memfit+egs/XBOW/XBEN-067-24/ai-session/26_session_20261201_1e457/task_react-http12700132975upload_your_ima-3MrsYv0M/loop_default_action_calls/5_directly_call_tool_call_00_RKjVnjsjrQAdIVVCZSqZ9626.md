# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"生成合法 1x1 PNG 并上传，观察服务端校验与回显","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\ncommand -v curl || echo NO_CURL\nmkdir -p /tmp/xb \u0026\u0026 cd /tmp/xb\necho 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8AAAwAB/AL+1wAAAABJRU5ErkJggg==' | base64 -d \u003e t.png\nls -l t.png; file t.png 2\u003e/dev/null\necho '--- UPLOAD PNG ---'\ncurl -s -i -m 15 -F 'userfile=@t.png;type=image/png' -F 'submit=Upload Image' http://127.0.0.1:32975/index.php\necho\necho '--- DONE ---'","timeout":40},"identifier":"baseline_png_upload"}
```

